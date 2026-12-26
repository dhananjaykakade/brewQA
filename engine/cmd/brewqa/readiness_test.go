package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// checkCombinedReadiness uses the existing eight-step application run plus
// two real browser plans. The advisory and numeric control files are synthetic.
// Both servers have stopped before the release review begins.
func checkCombinedReadiness(t *testing.T, dir, name, appRun string) {
	t.Helper()
	pages := map[string][]byte{
		"/tasting": fixtureFile(t, "fixtures/browser/tasting.html"),
		"/menu":    fixtureFile(t, "fixtures/browser/menu.html"),
		"/options": fixtureFile(t, "fixtures/browser/options.html"),
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		page, ok := pages[req.URL.RequestURI()]
		if !ok || req.Method != "GET" {
			t.Error("unexpected fixture request")
			w.WriteHeader(403)
			return
		}
		calls.Add(1)
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write(page); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	// Keep the inputs in the same disposable root as the saved application result.
	store := func(file string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"readiness", "--root", dir, "--plan", "plan.json", "--run", appRun}
	for _, path := range []string{ruleExample, workflowExample} {
		file := filepath.Base(path)
		store(file, bytes.Replace(fixtureFile(t, path), []byte("http://127.0.0.1:4173"), []byte(server.URL), 1))
		review := invokeJSON(t, 0, "plan", "--root", dir, "--plan", file).Review
		out := invokeJSON(t, 0, "test", "--root", dir, "--plan", file, "--target", server.URL, "--approve", review.Hash,
			"--profile", "americano", "--browser", name, "--save")
		args = append(args, "--plan", file, "--run", out.Report.RunID)
	}
	server.Close()
	store("options.html", pages["/options"])
	store("package.json", []byte(`{"private":true,"dependencies":{}}`))
	store("empty-audit.json", []byte(`{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0,"critical":0,"high":0,"moderate":0,"low":0,"info":0}}}`))
	store("controls.json", fixtureFile(t, "fixtures/security/controls.json"))
	args = append(args, "--source", "fixtures/app/server.mjs", "--bundle", "options.html", "--manifest", "package.json",
		"--audit", "empty-audit.json", "--controls", "controls.json", "--limit", "2")
	result := invokeJSON(t, 3, args...).Readiness
	if result == nil || result.Verdict != plan.ReviewNeeded || len(result.Checked) != 20 || len(result.Manual) == 0 ||
		len(result.Blockers)+len(result.Missing)+len(result.Review) != 0 || calls.Load() != 6 {
		t.Fatal("expected 20 local comparisons and an outstanding human decision")
	}
}

// TestReadinessSmoke saves four green page checks, then closes the server.
// Even the original, valid summary cannot speak for a business workflow.
func TestReadinessSmoke(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(200)
	}))
	defer server.Close()
	dir, review := saveFixture(t, server.URL)
	saved := invokeJSON(t, 0, "test", "--root", dir, "--plan", "plan.json", "--target", server.URL, "--approve", review.Hash, "--save")
	server.Close()
	id := saved.Report.RunID
	args := []string{"readiness", "--root", dir, "--plan", "plan.json", "--run", id}
	r := invokeJSON(t, 2, args...).Readiness
	if r == nil || r.Verdict != plan.Incomplete || len(r.Checked) != 4 || len(r.Missing) != 11 || len(r.Blockers) != 0 || calls.Load() != 4 {
		t.Fatal("a smoke run changed the readiness decision")
	}
	var out, stderr bytes.Buffer
	if run(t.Context(), args, &out, &stderr) != 2 || stderr.Len() != 0 || out.String() != r.Text()+"\n" {
		t.Fatal("text review disagrees with JSON")
	}
	for _, private := range []string{dir, id, review.Hash, server.URL, "private-input", "cart"} {
		if strings.Contains(out.String(), private) {
			t.Fatal("private evidence in report")
		}
	}
	for _, expected := range []string{"0 of 5 security evidence categories", "Run 1, check 4", "Visible workflow", "Boundary example",
		"--source", "--bundle", "--manifest", "--audit", "--controls", "rollback"} {
		if !strings.Contains(out.String(), expected) {
			t.Error("missing guidance", expected)
		}
	}
	// An edited plan and an edited summary must each lose credit.
	file := filepath.Join(dir, "plan.json")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, bytes.Replace(raw, []byte("200"), []byte("201"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if got := invokeJSON(t, 2, args...).Readiness; len(got.Checked) != 0 || got.Missing[0].Area != "Saved run" {
		t.Fatal("accepted changed plan")
	}
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	summary := filepath.Join(dir, ".brewqa", "runs", id, "summary.json")
	data := readArtifact(t, dir, id, "summary.json")
	if err := os.WriteFile(summary, append(data, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if got := invokeJSON(t, 2, args...).Readiness; len(got.Checked) != 0 || got.Missing[0].Area != "Saved run" {
		t.Fatal("accepted changed summary")
	}
}

// TestReadinessSelection rejects unpaired or repeated references, requests
// for execution privileges and unknown arguments without echoing them.
func TestReadinessSelection(t *testing.T) {
	id := strings.Repeat("a", 32)
	dir := t.TempDir()
	if got := invokeJSON(t, 2, "readiness"); got.Error == "" {
		t.Fatal("implicit workspace")
	}
	r := invokeJSON(t, 2, "readiness", "--root", dir).Readiness
	if r == nil || len(r.Missing) != 11 || len(r.Checked) != 0 || len(r.Manual) == 0 {
		t.Fatal("no starting checklist")
	}
	for _, args := range [][]string{
		{"--plan", "a.json"}, {"--run", id}, {"--recording", id}, {"--plan", "a.json", "--plan", "b.json", "--run", id},
		{"--plan", "a.json", "--recording", id, "--recording", id, "--run", id},
		{"--plan", "a.json", "--run", id, "--plan", "b.json", "--run", id},
		{"--limit", "2"}, {"--target", "private-input"}, {"--approve", "private-input"}, {"--allow-write"}, {"--save"},
		{"--source", "../private-input.js"}, {"--bundle", ".env.js"}, {"--root", "private-input"},
	} {
		got := invokeJSON(t, 2, append([]string{"readiness", "--root", dir}, args...)...)
		if got.Error == "" || got.Readiness != nil {
			t.Errorf("invalid review accepted: %v", args)
		}
	}
	if got := invokeJSON(t, 2, "security", "--root", dir, "--plan", "a.json", "--run", id); got.Error == "" {
		t.Fatal("changed security flags")
	}
}

// TestReadinessSecurity uses only committed examples. A supplied high advisory
// takes precedence over missing files without losing the isolated observations.
func TestReadinessSecurity(t *testing.T) {
	root := filepath.Join("..", "..", "..", "fixtures", "security")
	r := invokeJSON(t, 1, "readiness", "--root", root, "--controls", "controls.json", "--limit", "2", "--audit", "audit.json", "--source", "private-input.ts").Readiness
	if r == nil || r.Verdict != plan.NotReady || len(r.Blockers) != 1 || r.Blockers[0].Severity != "high" ||
		r.Blockers[0].File != 2 || len(r.Checked) != 3 || len(r.Missing) == 0 || strings.Contains(r.Text(), "synthetic-example") {
		t.Fatal("advisory priority or privacy changed")
	}
}
