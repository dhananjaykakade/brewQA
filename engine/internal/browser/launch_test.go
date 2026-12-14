package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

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
