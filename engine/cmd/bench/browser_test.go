package main

// Before trusting a timing, the tests confirm which browser was selected, which page was served
// and whether the interaction actually worked.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

// TestBrowserChoice checks the default run and the allowed browser names. A misspelled choice
// must fail.
func TestBrowserChoice(t *testing.T) {
	if name, ok := browserChoice(nil); name != "" || !ok {
		t.Fatal("default must stay browser-free")
	}
	for _, want := range []string{"chrome", "edge", "chromium"} {
		if name, ok := browserChoice([]string{"--browser", want}); name != want || !ok {
			t.Fatalf("rejected %s", want)
		}
	}
	for _, args := range [][]string{
		{"chrome"}, {"--browser"}, {"--browser", "./chrome"}, {"--browser", "other"},
		{"--browser", "chrome", "--target", "http://127.0.0.1:3000"},
	} {
		if _, ok := browserChoice(args); ok {
			t.Fatal("accepted additional scope")
		}
	}
}

// TestBrowserFixture checks the local greeting page and makes sure unrelated requests are
// turned away.
func TestBrowserFixture(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/", 200}, {"POST", "/", 400}, {"GET", "/other", 400}, {"GET", "/?a", 400},
	} {
		w := httptest.NewRecorder()
		serveGreeting(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s %s got %d", tc.method, tc.path, w.Code)
		}
	}
}

// TestApprovedGreeting runs the exact greeting with the browser chosen in BREWQA_TEST_BROWSER.
// The browser case is skipped when that choice is absent.
func TestApprovedGreeting(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" || (runtime.GOOS != "windows" && runtime.GOOS != "linux") {
		t.Skip("requires an approved test browser on Windows or Linux")
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		serveGreeting(w, r)
	}))
	defer srv.Close()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	req, err := fixture(root, srv.URL, name)
	if err != nil {
		t.Fatal(err)
	}
	got := measure(t.Context(), root, req)
	if got.Error != "" || hits.Load() != 1 || got.usage == nil || got.product == "" ||
		got.RunnerRSS <= 0 || got.BrowserRSS <= 0 || got.ChildrenRSS <= 0 || got.ChildCount <= 0 ||
		got.FirstResultNS <= 0 || got.SuiteNS < got.FirstResultNS || got.ReportNS <= 0 {
		t.Fatalf("invalid greeting trial: %+v", got)
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), "Sam") || strings.Contains(strings.ToLower(string(raw)), "pid") {
		t.Fatal("unexpected worker output")
	}
	// Replace the file with a well-formed but unapproved assertion.
	changed := greetingPlan(srv.URL)
	want := "Hello, Ada!"
	changed.Tasks[0].Steps[2].Value = &want
	data, err := json.Marshal(changed)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(req.File, data, 0600); err != nil {
		t.Fatal(err)
	}
	if failed := measure(t.Context(), root, req); failed.Error != "SUITE_FAILED" || failed.usage != nil ||
		failed.FirstResultNS != 0 || hits.Load() != 1 {
		t.Fatal("altered plan executed or was sampled")
	}
}
