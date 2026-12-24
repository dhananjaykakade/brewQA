package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// privateLink receives only the link printed to the operator, never a command
// from a website. For example, a rejected plan must produce no link at all.
type privateLink chan string

// Write hands the temporary address to the test browser without logging it.
func (c privateLink) Write(data []byte) (int, error) {
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "http://127.0.0.1:") {
			c <- strings.TrimSpace(line)
		}
	}
	return len(data), nil
}

// TestConnectOneRun drives an actual listener and the shared runner. For
// example, Ctrl+C before approval prevents any visit. During the first visit
// it stops the second page from opening.
func TestConnectOneRun(t *testing.T) {
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
	for _, mode := range []string{"cancel", "interrupt", "stop-running", "edit", "run", "save"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			var hits atomic.Int32
			app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				if mode == "stop-running" {
					cancel()
					select {
					case <-r.Context().Done():
					case <-time.After(3 * time.Second):
						t.Error("request remained open after cancellation")
					}
				}
				if r.URL.Path != "/" {
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer app.Close()
			dir := t.TempDir()
			file := filepath.Join(dir, "page.json")
			body := bytes.ReplaceAll(fixtureFile(t, "packages/contracts/examples/espresso-dependencies.v1.json"), []byte("http://127.0.0.1:3000"), []byte(app.URL))
			if err := os.WriteFile(file, body, 0600); err != nil {
				t.Fatal(err)
			}
			links, done := make(privateLink, 1), make(chan int, 1)
			var output, diagnostic bytes.Buffer
			go func() {
				done <- run(ctx, []string{"connect", "--root", dir, "--plan", "page.json", "--target", app.URL}, &output, io.MultiWriter(links, &diagnostic))
			}()
			var link string
			select {
			case link = <-links:
			case code := <-done:
				t.Fatalf("stopped before review with %d", code)
			case <-ctx.Done():
				t.Fatal("no link")
			}
			review, err := client.Get(link)
			if err != nil {
				t.Fatal(err)
			}
			html, err := io.ReadAll(review.Body)
			if closeErr := review.Body.Close(); err != nil || closeErr != nil || review.StatusCode != 200 ||
				!bytes.Contains(html, []byte(app.URL)) || !bytes.Contains(html, []byte("page.json")) || hits.Load() != 0 {
				t.Fatal("preview failed or reached the app")
			}
			wantCode, wantHits := 2, int32(0)
			wantText := "CONNECTION_CANCELLED"
			values := url.Values{"decision": {"approve"}, "visit": {"yes"}}
			switch mode {
			case "cancel":
				values.Set("decision", "cancel")
				values.Set("save", "yes")
			case "interrupt":
				cancel()
			case "stop-running":
				wantHits, wantText = 1, "INCOMPLETE"
			case "edit":
				if err := os.WriteFile(file, bytes.ReplaceAll(body, []byte("404"), []byte("200")), 0600); err != nil {
					t.Fatal(err)
				}
				wantText = "APPROVAL_MISMATCH"
			default:
				wantCode, wantHits, wantText = 0, 2, "PASSED CHECKED SCOPE"
				if mode == "save" {
					values.Set("save", "yes")
				}
			}
			if mode != "interrupt" {
				post, err := http.NewRequest("POST", link, strings.NewReader(values.Encode()))
				if err != nil {
					t.Fatal(err)
				}
				post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				post.Header.Set("Origin", "http://"+post.URL.Host)
				reply, err := client.Do(post)
				if err != nil {
					t.Fatal(err)
				}
				text, err := io.ReadAll(reply.Body)
				if closeErr := reply.Body.Close(); err != nil || closeErr != nil || reply.StatusCode != 200 || bytes.Contains(text, []byte(app.URL)) {
					t.Fatal("invalid acknowledgement or exposed target")
				}
			}
			select {
			case code := <-done:
				if code != wantCode || hits.Load() != wantHits || !strings.Contains(output.String()+diagnostic.String(), wantText) {
					t.Fatalf("code %d, requests %d, expected %s", code, hits.Load(), wantText)
				}
			case <-time.After(15 * time.Second):
				t.Fatal("review did not close")
			}
			if response, err := client.Get(link); err == nil {
				response.Body.Close()
				t.Fatal("listener still open")
			}
			_, statErr := os.Stat(filepath.Join(dir, ".brewqa"))
			if mode == "save" {
				if statErr != nil || !strings.Contains(output.String(), "Run ID:") {
					t.Fatal("approved report missing")
				}
			} else if !os.IsNotExist(statErr) {
				t.Fatal("unexpected write")
			}
		})
	}
}

// TestConnectRejectsScope checks that command-line shortcuts cannot replace a
// person's decision. For example, --save is a checkbox inside the review.
func TestConnectRejectsScope(t *testing.T) {
	base := []string{"--root", "../../..", "--plan", "packages/contracts/examples/espresso-dependencies.v1.json", "--target", "http://127.0.0.1:3000"}
	for _, args := range [][]string{
		nil, base[:4], append(base, "--approve", "yes"), append(base, "--save"),
		append(base, "--root", "."), append(base, "--browser", "chrome"),
		append(base, "--json"), append(base[:4:4], "--target", "https://example.invalid"),
	} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		var terminal bytes.Buffer
		out := connectCommand(ctx, args, &terminal)
		cancel()
		if out.Error == "" || terminal.Len() != 0 || out.Report != nil {
			t.Fatal("unexpected review or approval")
		}
	}
	if readableChoice("one\ntwo") || readableChoice("folder\u202e") || !readableChoice("Café & co") {
		t.Fatal("ambiguous folder name")
	}
}
