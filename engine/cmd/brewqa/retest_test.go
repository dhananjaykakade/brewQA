package main

// Exercise the path from a reported problem to a new run showing whether the fix worked.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// saveFixture creates a checklist with dependencies. Rechecking a later page can require an
// earlier page to open first.
func saveFixture(t *testing.T, target string) (string, plan.Review) {
	t.Helper()
	dir := t.TempDir()
	data := fmt.Sprintf(`{"schemaVersion":"1.0","planId":"cart","profile":"espresso","target":%q,"tasks":[
		{"id":"cart","kind":"http","method":"GET","path":"/private-input/cart","expect":{"status":200},"timeoutMs":3000,"dependsOn":["home"],"required":true},
		{"id":"home","kind":"http","method":"GET","path":"/private-input/home","expect":{"status":200},"timeoutMs":3000,"dependsOn":["ready"],"required":true},
		{"id":"ready","kind":"http","method":"GET","path":"/private-input/ready","expect":{"status":200},"timeoutMs":3000,"dependsOn":[],"required":true},
		{"id":"other","kind":"http","method":"GET","path":"/private-input/other","expect":{"status":200},"timeoutMs":3000,"dependsOn":[],"required":true}
	]}`, target)
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	review, err := plan.Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	return dir, review
}

// readArtifact reads one named piece of evidence from the selected run. The test can compare a
// saved summary before and after a retest.
func readArtifact(t *testing.T, dir, id, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".brewqa", "runs", id, file))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestRunFixRetest checks that a repair gets a new result and keeps the previous evidence. The
// new record points back to its original run.
func TestRunFixRetest(t *testing.T) {
	var fixed atomic.Bool
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.Header().Set("X-Test", "private-input")
		if r.URL.Path == "/private-input/cart" && !fixed.Load() {
			http.Error(w, "private-input", 503)
		}
	}))
	defer srv.Close()
	dir, review := saveFixture(t, srv.URL)
	args := []string{"--root", dir, "--plan", "plan.json", "--target", srv.URL, "--approve", review.Hash}
	plain := invokeJSON(t, 1, append([]string{"test"}, args...)...)
	if _, err := os.Stat(filepath.Join(dir, ".brewqa")); !os.IsNotExist(err) || plain.Report.RunID != "" {
		t.Fatal("test persisted data without --save")
	}

	first := invokeJSON(t, 1, append([]string{"test", "--save"}, args...)...)
	id := first.Report.RunID
	if len(id) != 32 || !strings.Contains(first.text(), ".brewqa/runs/"+id+"/report.html") {
		t.Fatal(first.text())
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, dir, id, file)
		if bytes.Contains(data, []byte("private-input")) || bytes.Contains(data, []byte(srv.URL)) ||
			bytes.Contains(data, []byte(dir)) || !bytes.Contains(data, []byte("STATUS_MISMATCH")) {
			t.Errorf("unexpected or missing evidence in %s", file)
		}
	}
	before := readArtifact(t, dir, id, "summary.json")
	fixed.Store(true)
	mu.Lock()
	paths = nil
	mu.Unlock()
	retest := append([]string{"retest", "--run", id, "--only", "cart", "--only", "home"}, args...)
	second := invokeJSON(t, 0, append(retest, "--save")...)
	mu.Lock()
	got := slices.Clone(paths)
	mu.Unlock()
	if !slices.Equal(got, []string{"/private-input/ready", "/private-input/home", "/private-input/cart"}) {
		t.Fatalf("unexpected retest order %v", got)
	}
	r := second.Report
	if r.Hash != review.Hash || r.RetestOf != id || r.RunID == "" || r.RunID == id || r.TotalTasks != 4 ||
		!slices.Equal(r.Selected, []string{"cart", "home"}) || len(r.Results) != 3 || r.Results[2].Expected != 200 ||
		r.Results[2].Actual != 200 || !strings.Contains(second.text(), "3 of 4 checks") {
		t.Fatalf("unexpected retest %+v", r)
	}
	if !bytes.Equal(before, readArtifact(t, dir, id, "summary.json")) ||
		!bytes.Contains(readArtifact(t, dir, r.RunID, "report.html"), []byte(id)) {
		t.Fatal("lost run history or parent link")
	}
	nested := append([]string{"retest", "--run", r.RunID, "--only", "ready"}, args...)
	third := invokeJSON(t, 0, nested...)
	if third.Report.RunID != "" || third.Report.RetestOf != r.RunID || len(third.Report.Results) != 1 {
		t.Fatal("unsaved retest was not targeted")
	}
	nested[4] = "other"
	if out := invokeJSON(t, 2, nested...); out.Error != "INVALID_RETEST_SELECTION" {
		t.Fatal("retest expanded previous scope", out)
	}
}

// TestRetestPreflight blocks an unsuitable retest before sending a request. A changed plan
// cannot reuse an earlier approval.
func TestRetestPreflight(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer srv.Close()
	dir, review := saveFixture(t, srv.URL)
	base := []string{"--root", dir, "--plan", "plan.json", "--save"}
	approved := []string{"--target", srv.URL, "--approve", review.Hash}
	first := invokeJSON(t, 0, append(append([]string{"test"}, base...), approved...)...)
	id := first.Report.RunID
	before := calls.Load()
	// Try a retest with one changed option and expect a refusal before any request.
	run := func(flags ...string) output {
		t.Helper()
		return invokeJSON(t, 2, append(append([]string{"retest"}, base...), flags...)...)
	}
	for _, flags := range [][]string{
		{}, {"--run", id}, {"--only", "cart"}, {"--run", "../private-input", "--only", "cart"},
		{"--run", strings.Repeat("f", 32), "--only", "cart"}, {"--run", id, "--only", "missing"},
		{"--run", id, "--only", "cart", "--only", "cart"}, {"--run", id, "--only", "cart", "--expect", "503"},
	} {
		if out := run(append(flags, approved...)...); out.Error == "" || out.Report != nil {
			t.Fatal("missing preflight rejection", out)
		}
	}
	selected := []string{"--run", id, "--only", "cart"}
	for _, flags := range [][]string{nil, {"--target", srv.URL}, {"--target", srv.URL + "/", "--approve", review.Hash}} {
		run(append(selected, flags...)...)
	}
	review.Plan.Tasks[0].Expect.Status = 503
	changed, err := json.Marshal(review.Plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), changed, 0600); err != nil {
		t.Fatal(err)
	}
	if out := run(append(selected, approved...)...); out.Error != "APPROVAL_MISMATCH" {
		t.Fatal("accepted stale approval", out)
	}
	newReview, err := plan.Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	if out := run(append(selected, "--target", srv.URL, "--approve", newReview.Hash)...); out.Error != "RUN_PLAN_MISMATCH" {
		t.Fatal("changed assertion passed as a retest", out)
	}
	entries, err := os.ReadDir(filepath.Join(dir, ".brewqa", "runs"))
	if err != nil || len(entries) != 1 || calls.Load() != before {
		t.Fatal("denied retest wrote a run or contacted the service", err)
	}
}
