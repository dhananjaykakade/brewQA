package main

// Test what a real person can do in a fresh browser, including how a broken journey is
// reported.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// fixtureFile reads a named sample from this repository. A missing menu page stops the test
// before the browser opens.
func fixtureFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// browserFixture points the shared greeting plan at the temporary server and previews the exact
// actions. The preview must show the greeting script as well as the expected text.
func browserFixture(t *testing.T, target string) (string, plan.Review) {
	t.Helper()
	dir := t.TempDir()
	data := fixtureFile(t, "packages/contracts/examples/americano-browser.v1.1.json")
	data = bytes.Replace(data, []byte("http://127.0.0.1:4173"), []byte(target), 1)
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	review := invokeJSON(t, 0, "plan", "--root", dir, "--plan", "plan.json")
	if review.Review == nil || !strings.Contains(review.text(), "expectText") || !strings.Contains(review.text(), "/greeting.js") {
		t.Fatal("incomplete preview")
	}
	return dir, *review.Review
}

// TestApprovedLinkJourney checks the journey from the menu to the options screen. A changed
// link must be stopped before the other page is contacted.
func TestApprovedLinkJourney(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER for the multi-page fixture")
	}
	menu := fixtureFile(t, "fixtures/browser/menu.html")
	options := fixtureFile(t, "fixtures/browser/options.html")
	var changed atomic.Bool
	var unexpected, visits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		var content []byte
		switch r.URL.Path {
		case "/menu":
			content = menu
			if changed.Load() {
				content = bytes.Replace(menu, []byte("/options"), []byte("/forbidden"), 1)
			}
		case "/options":
			visits.Add(1)
			content = options
		default:
			unexpected.Add(1)
			w.WriteHeader(403)
			return
		}
		if _, err := w.Write(content); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	data := fixtureFile(t, "packages/contracts/examples/americano-journey.v1.2.json")
	data = bytes.Replace(data, []byte("http://127.0.0.1:4173"), []byte(srv.URL), 1)
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	preview := invokeJSON(t, 0, "plan", "--root", dir, "--plan", "plan.json")
	args := []string{"test", "--root", dir, "--plan", "plan.json", "--target", srv.URL, "--profile", "americano", "--browser", name, "--approve", preview.Review.Hash}
	out := invokeJSON(t, 0, args...)
	if out.Report.Verdict != plan.Passed || out.Report.Results[0].Steps != 7 {
		t.Fatal(out.Report)
	}
	changed.Store(true)
	out = invokeJSON(t, 2, args...)
	if out.Report == nil || out.Report.Results[0].Code != "BROWSER_ACTION_DENIED" || out.Report.Results[0].FailedStep != 2 || unexpected.Load() != 0 || visits.Load() != 1 {
		t.Fatal(out.Report)
	}
}

// TestBrowserApprovalBeforeStartup proves that a changed expectation or stale approval cannot
// start a browser. The server should receive zero requests.
func TestBrowserApprovalBeforeStartup(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	dir, r := browserFixture(t, srv.URL)
	args := []string{"test", "--root", dir, "--plan", "plan.json", "--target", srv.URL, "--approve", r.Hash, "--save"}
	for _, extra := range [][]string{
		nil, {"--profile", "americano"}, {"--browser", "chrome"}, {"--profile", "americano", "--browser", "./chrome"},
		{"--profile", "americano", "--browser", "chrome", "--approve", "stale"},
		{"--profile", "americano", "--browser", "chrome", "--target", srv.URL + "/"},
	} {
		out := invokeJSON(t, 2, append(args, extra...)...)
		if out.Error == "" || out.Report != nil {
			t.Fatal("unexpected execution", out)
		}
	}
	changed := "Hello, stranger!"
	r.Plan.Tasks[0].Steps[2].Value = &changed
	data, err := json.Marshal(r.Plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	out := invokeJSON(t, 2, append(args, "--profile", "americano", "--browser", "chrome")...)
	if out.Error != "APPROVAL_MISMATCH" || hits.Load() != 0 {
		t.Fatal("changed assertion reached execution")
	}
	if _, err := os.Stat(filepath.Join(dir, ".brewqa")); !os.IsNotExist(err) {
		t.Fatal("unapproved write")
	}
}

// TestChromiumJourney types a name and clicks the greeting button. A wrong greeting must
// remain a failed assertion when it is saved. CI opts in on both operating systems, so a
// missing browser fails verification.
func TestChromiumJourney(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER=chrome to run the live browser fixture")
	}
	html := fixtureFile(t, "fixtures/browser/index.html")
	clean := fixtureFile(t, "fixtures/browser/clean/greeting.js")
	buggy := fixtureFile(t, "fixtures/browser/buggy/greeting.js")
	var mode atomic.Int32
	var documents, scripts, unexpected atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			documents.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if _, err := w.Write(html); err != nil {
				t.Error(err)
			}
		case "/greeting.js":
			scripts.Add(1)
			w.Header().Set("Content-Type", "text/javascript")
			body := clean
			switch mode.Load() {
			case 0:
				body = buggy
			case 2:
				body = []byte(`console.error('private-input')`)
			case 3:
				body = []byte(`const img = new Image(); img.src = '/unapproved';`)
			}
			// A reused browsing context would expose the previous identity.
			body = append([]byte("if(localStorage.getItem('seen'))throw Error('private-input'); localStorage.setItem('seen','yes');\n"), body...)
			if _, err := w.Write(body); err != nil {
				t.Error(err)
			}
		default:
			unexpected.Add(1)
			http.Error(w, "private-input", 403)
		}
	}))
	defer srv.Close()
	dir, review := browserFixture(t, srv.URL)
	args := []string{"--root", dir, "--plan", "plan.json", "--profile", "americano", "--browser", name, "--target", srv.URL, "--approve", review.Hash, "--save"}
	first := invokeJSON(t, 1, append([]string{"test"}, args...)...)
	if first.Report == nil || first.Report.Verdict != plan.NotReady || first.Report.Results[0].Code != "TEXT_MISMATCH" || first.Report.Results[0].FailedStep != 3 {
		t.Fatalf("seeded defect did not fail the assertion %+v", first.Report)
	}
	mode.Store(1)
	second := invokeJSON(t, 0, append([]string{"retest", "--run", first.Report.RunID, "--only", "greeting"}, args...)...)
	if second.Report == nil || second.Report.RetestOf != first.Report.RunID || second.Report.Verdict != plan.Passed || second.Report.Results[0].Steps != 3 {
		t.Fatal("clean retest failed", second.Report)
	}
	for _, run := range []string{first.Report.RunID, second.Report.RunID} {
		for _, file := range []string{"report.html", "events.jsonl", "summary.json"} {
			data := string(readArtifact(t, dir, run, file))
			for _, private := range []string{srv.URL, "Sam", "stranger", "private-input", "greeting.js"} {
				if strings.Contains(data, private) {
					t.Fatal("private page data in", file)
				}
			}
		}
	}
	mode.Store(2)
	if out := invokeJSON(t, 1, append([]string{"test"}, args...)...); out.Report.Results[0].Code != "CONSOLE_ERROR" {
		t.Fatal("missed console error", out.Report)
	}
	mode.Store(3)
	if out := invokeJSON(t, 2, append([]string{"test"}, args...)...); out.Report == nil || out.Report.Results[0].Code != "BROWSER_REQUEST_DENIED" {
		t.Fatal("unexpected request disposition", out.Report)
	}
	if unexpected.Load() != 0 || documents.Load() != 4 || scripts.Load() != 4 {
		t.Fatalf("requests %d/%d/%d", documents.Load(), scripts.Load(), unexpected.Load())
	}
}
