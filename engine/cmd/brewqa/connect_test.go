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
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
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
		append(slices.Clone(base), "--only", "home"), append(slices.Clone(base), "--run", "missing"),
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

// TestConnectRetest follows a failed cart to a fresh, scoped approval. The cart
// needs two earlier checks. The unrelated fourth page must stay untouched.
func TestConnectRetest(t *testing.T) {
	var hits atomic.Int32
	var repaired atomic.Bool
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if strings.HasSuffix(r.URL.Path, "/cart") && !repaired.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer app.Close()
	dir, review := saveFixture(t, app.URL)
	args := []string{"--root", dir, "--plan", "plan.json", "--target", app.URL}
	first := invokeJSON(t, 1, append([]string{"test", "--approve", review.Hash, "--save"}, args...)...).Report
	if first == nil || first.Verdict != plan.NotReady || first.RunID == "" {
		t.Fatal("expected a saved failure")
	}
	hits.Store(0)
	repaired.Store(true)
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	base := append(args, "--run", first.RunID, "--only", "cart")
	for _, extra := range [][]string{{"--only", "unknown"}, {"--only", "cart"}, {"--run", first.RunID}} {
		var terminal bytes.Buffer
		out := connectCommand(ctx, append(slices.Clone(base), extra...), &terminal)
		if out.Error == "" || terminal.Len() != 0 {
			t.Fatal("invalid selection reached the approval page")
		}
	}
	for _, damaged := range []bool{false, true} {
		hits.Store(0)
		links, done := make(privateLink, 1), make(chan output, 1)
		go func() { done <- connectCommand(ctx, base, links) }()
		var link string
		select {
		case link = <-links:
		case result := <-done:
			t.Fatal("retest stopped before review", result.Error)
		case <-ctx.Done():
			t.Fatal("no review")
		}
		client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
		response, err := client.Get(link)
		if err != nil {
			t.Fatal(err)
		}
		page, err := io.ReadAll(response.Body)
		if closeErr := response.Body.Close(); err != nil || closeErr != nil || response.StatusCode != 200 {
			t.Fatal("could not read the review")
		}
		for _, label := range []string{first.RunID, "3 of 4 checks", "/ready", "/home", "/cart"} {
			if !bytes.Contains(page, []byte(label)) {
				t.Fatal("missing retest detail", label)
			}
		}
		if bytes.Contains(page, []byte("/other")) || hits.Load() != 0 {
			t.Fatal("broader than the requested preview")
		}
		if damaged {
			// Even after a valid preview, removing the earlier evidence stops the run.
			if err := os.WriteFile(filepath.Join(dir, ".brewqa", "runs", first.RunID, "summary.json"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequestWithContext(ctx, "POST", link, strings.NewReader("decision=approve&visit=yes&save=yes"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://"+req.URL.Host)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reply, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := reply.Body.Close(); err != nil || reply.StatusCode != 200 {
			t.Fatal("could not approve retest")
		}
		select {
		case result := <-done:
			run := result.Report
			if damaged {
				if result.Error != "RUN_UNREADABLE" || run != nil || hits.Load() != 0 {
					t.Fatal("changed evidence accepted")
				}
			} else if run == nil || run.RunID == "" || run.RunID == first.RunID || run.RetestOf != first.RunID ||
				run.Hash != first.Hash || run.Verdict != plan.Passed || !slices.Equal(run.Selected, []string{"cart"}) || hits.Load() != 3 {
				t.Fatal("retest lost scope or history", result.Error)
			}
		case <-ctx.Done():
			t.Fatal("retest did not finish")
		}
	}
}
