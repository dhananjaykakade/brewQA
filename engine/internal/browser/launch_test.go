package browser

// These checks distinguish an app failure from a browser that could not safely start or load
// its approved content.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestStartupRefusal checks that only a known refusal stops startup. A harmless diagnostic
// leaves the browser running.
func TestStartupRefusal(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	check := &startupCheck{cancel: stop}
	for i, line := range []string{"unrelated private text", "DevTools remote debugging requires a non-default data directory."} {
		n, err := check.Write([]byte(line))
		if n != len(line) || err != nil || check.denied != (i == 1) || check.denied != (ctx.Err() != nil) {
			t.Fatal("unexpected startup diagnosis")
		}
	}
}

// TestFallbackProxyRefusesConnections verifies that a fallback connection closes promptly
// without a response. The browser should not sit waiting for an outside service.
func TestFallbackProxyRefusesConnections(t *testing.T) {
	sink, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- refuseConnections(sink) }()
	defer func() {
		if err := errors.Join(sink.Close(), <-stopped); err != nil {
			t.Error(err)
		}
	}()
	conn, err := net.DialTimeout("tcp4", sink.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if n, err := conn.Read(make([]byte, 1)); n != 0 || err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("fallback connection was not closed promptly")
	}
}

// TestChromiumRedirect checks that a page cannot lead the browser to a second location without
// review.
func TestChromiumRedirect(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to run the installed browser")
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, "/denied", http.StatusFound)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var commands, events, requests int
	err := withBrowser(ctx, name, func(c *client) error {
		p := newPage(c, srv.URL, "/", nil)
		err := p.open()
		commands, events, requests = c.id, c.events, p.requests
		return err
	})
	var denied problem
	if !errors.As(err, &denied) || denied.code != "REDIRECT_DENIED" || hits.Load() != 1 {
		t.Fatalf("redirect check failed after %d commands, %d reads, %d requests, %d hits (timeout=%t, protocol=%t, refused=%t)",
			commands, events, requests, hits.Load(), ctx.Err() != nil, errors.Is(err, errProtocol), errors.Is(err, errDebugDenied))
	}
}

// TestScopeAndStartup rejects unsupported browser choices and invalid asset lists before
// launch. An arbitrary executable path must fail.
func TestScopeAndStartup(t *testing.T) {
	target := "http://127.0.0.1:4173"
	text := "Synthetic"
	last := Step{Action: "expectText", TestID: "out", Value: &text}
	valid := []Step{{Action: "fill", TestID: "entry", Value: &text}, {Action: "click", TestID: "go"}, last}
	if !Valid(target, "/", []string{"/script.js"}, valid) {
		t.Fatal("valid flow rejected")
	}
	for _, steps := range [][]Step{
		nil, valid[:2], {{Action: "eval", TestID: "go"}, last}, {{Action: "click", TestID: "go", Value: &text}, last},
		{{Action: "fill", TestID: "entry"}, last}, {{Action: "click", TestID: "x,body"}, last},
	} {
		if Valid(target, "/", nil, steps) {
			t.Fatalf("accepted %+v", steps)
		}
	}
	for _, assets := range [][]string{{"/"}, {"//other.test"}, {"/app.js?secret"}, {"/a", "/a"}, {"/../a"}} {
		if Valid(target, "/", assets, valid) {
			t.Error("accepted asset", assets)
		}
	}
	called := false
	if err := withBrowser(t.Context(), "./chrome", func(*client) error { called = true; return nil }); !errors.Is(err, errMissing) || called {
		t.Fatalf("unexpected startup %v", err)
	}
	if out, _ := Run(t.Context(), "chrome", "https://example.invalid", "/", nil, valid); out.Outcome != "BLOCKED" {
		t.Fatal(out)
	}
}

// TestBrowserOrigin checks the address the browser displays. For example, HTTP port 80 can
// disappear from the displayed URL while remaining in the approval.
func TestBrowserOrigin(t *testing.T) {
	for target, want := range map[string]string{
		"http://127.0.0.1:80/":  "http://127.0.0.1",
		"http://[::1]:80":       "http://[::1]",
		"http://localhost:8080": "http://localhost:8080",
	} {
		c := newClient(t.Context(), &bytes.Buffer{}, strings.NewReader(""))
		p := newPage(c, target, "/home", []string{"/script.js"})
		if p.target != target || p.document != want+"/home" || p.assets[want+"/script.js"] != "/script.js" {
			t.Fatal("browser URL and approved transport origin do not agree")
		}
	}
}

// TestScopedRequests allows only approved resources and checks the limits on each. A cookie set
// by one response must not travel with another request.
func TestScopedRequests(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("request leaked credentials")
		}
		w.Header().Set("Set-Cookie", "private-input")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
		case "/redirect":
			http.Redirect(w, r, "/forbidden", 302)
			return
		case "/large":
			w.Header().Set("Content-Type", "text/javascript")
			w.WriteHeader(200)
			if _, err := w.Write(make([]byte, maxResource+1)); err != nil {
				t.Error(err)
			}
			return
		default:
			w.Header().Set("Content-Type", "text/javascript")
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	var sent bytes.Buffer
	p := newPage(newClient(t.Context(), &sent, strings.NewReader("")), srv.URL, "/", []string{"/app.js", "/redirect", "/large"})
	// Imitate a request for one resource to test which methods and addresses are allowed.
	request := func(method, url, kind string) error {
		raw := fmt.Sprintf(`{"requestId":"1","resourceType":%q,"request":{"url":%q,"method":%q,"headers":{"Cookie":"private-input"}}}`, kind, url, method)
		return p.request(json.RawMessage(raw))
	}
	if err := request("GET", srv.URL+"/", "Document"); err != nil {
		t.Fatal(err)
	}
	if err := request("GET", srv.URL+"/app.js", "Script"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 || strings.Contains(sent.String(), "private-input") || !strings.Contains(sent.String(), "Content-Security-Policy") {
		t.Fatal("unexpected browser headers")
	}
	for _, tc := range [][3]string{
		{"GET", srv.URL + "/", "Document"}, {"POST", srv.URL + "/app.js", "Script"}, {"GET", srv.URL + "/app.js", "XHR"},
		{"GET", srv.URL + "/other", "Script"}, {"GET", srv.URL + "/app.js?q=1", "Script"}, {"GET", "https://example.invalid/app.js", "Script"},
	} {
		if err := request(tc[0], tc[1], tc[2]); err == nil || err.Error() != "BROWSER_REQUEST_DENIED" {
			t.Errorf("bad request accepted %v", tc)
		}
	}
	if hits.Load() != 2 {
		t.Fatal("blocked request reached the app")
	}
	if err := request("GET", srv.URL+"/redirect", "Script"); err == nil || err.Error() != "REDIRECT_DENIED" || hits.Load() != 3 {
		t.Fatal("redirect was followed", err)
	}
	if err := request("GET", srv.URL+"/large", "Script"); err == nil || err.Error() != "BROWSER_RESOURCE_LIMIT" {
		t.Fatal("size limit ignored", err)
	}
}

// TestTypedInputAndEvents checks browser input and error events. An unexpected pop-up or a page
// exception must produce a clear reason.
func TestTypedInputAndEvents(t *testing.T) {
	const ready = `{"result":{"value":{"state":"ready","x":10,"y":15}}}`
	var in, out bytes.Buffer
	for i, reply := range []string{ready, "{}", ready, ready, "{}", "{}", ready} {
		fmt.Fprintf(&in, `{"id":%d,"result":%s}`, i+1, reply)
		in.WriteByte(0)
	}
	c := newClient(t.Context(), &out, &in)
	c.session = "fresh"
	p := newPage(c, "http://127.0.0.1:4173", "/", nil)
	value := "Hello 'Sam'"
	for _, step := range []Step{{"fill", "name", &value}, {"click", "greet", nil}, {"expectText", "result", &value}} {
		if err := p.perform(step); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Input.insertText", "mousePressed", "mouseReleased"} {
		if !strings.Contains(out.String(), name) {
			t.Errorf("missing real input command %s", name)
		}
	}
	for _, tc := range [][3]string{
		{"Runtime.consoleAPICalled", `{"type":"error","args":["private-input"]}`, "CONSOLE_ERROR"},
		{"Runtime.exceptionThrown", "{}", "PAGE_EXCEPTION"}, {"Page.windowOpen", "{}", "BROWSER_NAVIGATION_DENIED"},
		{"Log.entryAdded", `{"entry":{"source":"security","level":"error"}}`, "BROWSER_POLICY_DENIED"},
	} {
		err := p.handle(message{Method: tc[0], Params: json.RawMessage(tc[1])})
		if err == nil || err.Error() != tc[2] {
			t.Errorf("unexpected event result %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := newClient(ctx, &out, &in).call("Page.enable", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled command %v", err)
	}
}
