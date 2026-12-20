package evidence

// Rehearse interruptions and malformed reports in temporary directories to protect the saved
// history.

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// project opens a private folder for this test and schedules its cleanup. The user’s actual run
// history is never touched.
func project(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

// TestWorkflowEvidence protects saved progress. Two confirmed results cannot
// appear before a failure at step 3 if only step 1 was checked before it.
func TestWorkflowEvidence(t *testing.T) {
	root := project(t)
	writer, err := Begin(root, strings.Repeat("a", 64), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	}()
	row := TaskResult{ID: "coffee", Required: true, Kind: "browser", Browser: "chrome", Audit: true, Steps: 5, FailedStep: 3,
		Result: httpcheck.Result{Outcome: "FAIL", Code: "SCREEN_ERROR", Expected: 200, Actual: 200}}
	for _, invalid := range []*browser.Workflow{
		nil, {}, {Checkpoints: []int{1, 3, 5}, Matched: 2}, {Checkpoints: []int{1, 3, 5}, Matched: 0},
		{Checkpoints: []int{1, 1, 5}, Matched: 2}, {Checkpoints: []int{1, 4, 3, 5}, Matched: 1},
		{Checkpoints: []int{1, 3}, Matched: 1}, {Checkpoints: []int{2, 5}, Matched: 1},
	} {
		row.Workflow = invalid
		if !errors.Is(writer.Record(row), ErrWrite) {
			t.Fatal("allowed false progress", invalid)
		}
	}
	row.Workflow = &browser.Workflow{Checkpoints: []int{1, 3, 5}, Matched: 1}
	if err := writer.Record(row); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*TaskResult){
		func(r *TaskResult) { r.Audit = false },
		func(r *TaskResult) { r.Actual = 404 },
		func(r *TaskResult) { r.FailedStep = 0 },
		func(r *TaskResult) { r.FailedStep, r.Code = 2, "SCREEN_UNSETTLED" },
		func(r *TaskResult) { r.FailedStep, r.Code = 2, "TEXT_MISMATCH" },
		func(r *TaskResult) { r.Outcome, r.Code, r.FailedStep = "PASS", "", 0 },
	} {
		bad := row
		change(&bad)
		if bad.validWorkflow() {
			t.Fatal("accepted an impossible workflow", bad)
		}
	}
	report := Report{TotalTasks: 2, Results: []TaskResult{row, {ID: "missing", Required: true}}}
	if !errors.Is(writer.Finish(&report, "test"), ErrWrite) {
		t.Fatal("accepted mixed evidence")
	}
}

// TestRuleEvidence rejects a false pass before saving it and after reading a
// freshly checksummed file. A real rejection can still satisfy the plan.
func TestRuleEvidence(t *testing.T) {
	root := project(t)
	w, err := Begin(root, strings.Repeat("a", 64), "")
	if err != nil {
		t.Fatal(err)
	}
	row := TaskResult{ID: "odd-group", Required: true, Kind: "browser", Browser: "chrome", Audit: true, Steps: 2,
		Rule:   &browser.Rule{Case: "invalid", Expected: "invalid", Observed: "ariaInvalid"},
		Result: httpcheck.Result{Outcome: "PASS", Expected: 200, Actual: 200}}
	report := Report{TotalTasks: 1, Results: []TaskResult{row}}
	for _, observation := range []string{"private", "notChecked", "valid", "differentText"} {
		row.Rule.Observed = observation
		if !errors.Is(w.Record(row), ErrWrite) || !errors.Is(w.Finish(&report, "test"), ErrWrite) {
			t.Fatal("accepted false pass", observation)
		}
	}
	row.Rule.Observed = "ariaInvalid"
	if err := w.Record(row); err != nil {
		t.Fatal(err)
	}
	if err := w.Finish(&report, "test"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, report.RunID); err != nil {
		t.Fatal(err)
	}
	// A phone shows each case vertically. Keep the labels beside the values
	// so a reader knows which side the app supplied without scrolling back.
	html, err := root.ReadFile(filepath.Join(".brewqa", "runs", report.RunID, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cell := range []string{
		"An invalid example passes when the app rejects it as expected.",
		`data-label="Outcome" data-outcome="PASS">PASS`,
		`data-label="Expected">A field error`,
		`data-label="Actual">App marked the field invalid`,
		`data-label="Time">0 ms`,
		`data-label="Reason"`,
	} {
		if !bytes.Contains(html, []byte(cell)) {
			t.Fatal("missing offline result label", cell)
		}
	}
	row.Outcome, row.Code = "FAIL", "CONSOLE_ERROR"
	if !row.validRule() {
		t.Fatal("lost the field comparison after an independent page error")
	}
	row.Rule.Observed = "private"
	fake, err := (summary{SchemaVersion: 1, Report: report}).encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(filepath.Join(".brewqa", "runs", report.RunID, "summary.json"), fake, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, report.RunID); !errors.Is(err, ErrRead) {
		t.Fatal("a new checksum must not allow arbitrary page content", err)
	}
}

// TestInterruptedRunKeepsWholeEvents simulates an interruption while writing. The earlier
// complete events should survive and the unfinished run must be rejected.
func TestInterruptedRunKeepsWholeEvents(t *testing.T) {
	root := project(t)
	w, err := Begin(root, strings.Repeat("a", 64), "")
	if err != nil {
		t.Fatal(err)
	}
	row := TaskResult{ID: "one", Required: true, Result: httpcheck.Result{Outcome: "PASS", Expected: 200, Actual: 200}}
	if err := w.Record(row); err != nil {
		t.Fatal(err)
	}
	// Simulate an interrupted write. A leftover file must not be overwritten
	// or expose a partially written JSON line as the last event.
	if err := w.dir.WriteFile("events.jsonl.tmp", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := w.Record(row); !errors.Is(err, ErrWrite) {
		t.Fatalf("expected a write error, got %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, w.id); !errors.Is(err, ErrRead) {
		t.Fatal("unfinished run accepted")
	}
	data, err := root.ReadFile(filepath.Join(".brewqa", "runs", w.id, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("%d events", len(lines))
	}
	for i, line := range lines {
		var entry struct {
			RunID    string
			Sequence int
			Type     string
			Result   *TaskResult
		}
		if err := json.Unmarshal(line, &entry); err != nil || entry.RunID != w.id || entry.Sequence != i+1 {
			t.Fatalf("bad event %q", line)
		}
		if i == 0 && entry.Type != "started" || i == 1 && (entry.Type != "result" || entry.Result == nil || !reflect.DeepEqual(*entry.Result, row)) {
			t.Fatalf("bad event payload %q", line)
		}
	}
}

// TestSummaryAndEscapedReport checks the finished summary and offline page. Characters that
// resemble HTML must be displayed safely.
func TestSummaryAndEscapedReport(t *testing.T) {
	root := project(t)
	w, err := Begin(root, strings.Repeat("a", 64), "")
	if err != nil {
		t.Fatal(err)
	}
	row := TaskResult{ID: "<script>alert(1)</script>", Result: httpcheck.Result{Outcome: "BLOCKED", Code: "CANCELLED", Expected: 200}}
	r := Report{Hash: strings.Repeat("a", 64), PlanID: "check", TotalTasks: 1, Verdict: "INCOMPLETE", Results: []TaskResult{row}}
	if err := w.Record(row); err != nil {
		t.Fatal(err)
	}
	if err := w.Finish(&r, "test"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := Read(root, r.RunID)
	if err != nil || got.RunID != r.RunID || got.Hash != r.Hash || len(got.Results) != 1 || !reflect.DeepEqual(got.Results[0], row) {
		t.Fatalf("round trip %+v %v", got, err)
	}
	dir := filepath.Join(".brewqa", "runs", r.RunID)
	html, err := root.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil || bytes.Contains(html, []byte("<script>")) || !bytes.Contains(html, []byte("&lt;script&gt;")) || !bytes.Contains(html, []byte("CANCELLED")) {
		t.Fatal("missing or unescaped HTML", err)
	}
	if bytes.Contains(html, []byte("An invalid example")) {
		t.Fatal("showed rule advice on a report without rules")
	}
	events, err := root.ReadFile(filepath.Join(dir, "events.jsonl"))
	if err != nil || !bytes.Contains(events, []byte(`"type":"finished","verdict":"INCOMPLETE"`)) {
		t.Fatal("missing finish event", err)
	}
	name := filepath.Join(dir, "summary.json")
	data, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		data[:len(data)/2], append(bytes.Clone(data), data...),
		bytes.Replace(data, []byte(`"expectedStatus":200`), []byte(`"expectedStatus":503`), 1),
		bytes.Replace(data, []byte(`"schemaVersion":1`), []byte(`"schemaVersion":2`), 1),
		bytes.Replace(data, []byte(`"engineVersion"`), []byte(`"engineVersion":"other","engineVersion"`), 1),
		bytes.Repeat([]byte("x"), maxSummaryBytes+1),
	} {
		if err := root.WriteFile(name, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(root, r.RunID); !errors.Is(err, ErrRead) {
			t.Error("accepted invalid summary")
		}
	}
}

// TestDirectoryAndIDBoundaries tries invalid destinations and identifiers. A regular file must
// not be mistaken for a folder that can hold reports.
func TestDirectoryAndIDBoundaries(t *testing.T) {
	root := project(t)
	for _, id := range []string{"", "..", "../other", "dir/other", strings.Repeat("A", 32), strings.Repeat("0", 33)} {
		if _, err := Read(root, id); !errors.Is(err, ErrRead) {
			t.Errorf("accepted %q", id)
		}
	}
	if _, err := root.Stat(".brewqa"); !errors.Is(err, os.ErrNotExist) {
		t.Error("read created a directory")
	}
	if err := root.WriteFile(".brewqa", []byte("existing file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Begin(root, strings.Repeat("a", 64), ""); !errors.Is(err, ErrWrite) {
		t.Fatal("wrote into non-directory")
	}
}

// TestRefuseLinkedRunDirectory checks that a link cannot redirect evidence into another
// directory, even inside the same workspace.
func TestRefuseLinkedRunDirectory(t *testing.T) {
	root := project(t)
	if err := root.Mkdir("redirect", 0700); err != nil {
		t.Fatal(err)
	}
	if err := root.Symlink("redirect", ".brewqa"); err != nil {
		if runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission) {
			t.Skip("Windows account cannot create symlinks")
		}
		t.Fatal(err)
	}
	if _, err := Begin(root, strings.Repeat("a", 64), ""); !errors.Is(err, ErrWrite) {
		t.Fatal("accepted linked directory")
	}
	if _, err := root.Stat("redirect/runs"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote through symlink")
	}
}
