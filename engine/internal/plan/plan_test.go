package plan

// These tests use small plans and local servers to show when a checklist can run and how much
// of it finished.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// example is a compact starting plan. Tests change individual fields so any rejection has a
// clear cause.
const example = `{"schemaVersion":"1.0","planId":"smoke","target":"http://localhost:3000","profile":"espresso","tasks":[{"id":"home","kind":"http","method":"GET","path":"/","expect":{"status":200},"timeoutMs":5000,"dependsOn":[],"required":true}]}`

// fixture points a fresh copy of the sample plan at the temporary server chosen by the test.
func fixture(t *testing.T, target string) Document {
	t.Helper()
	var p Document
	if err := json.Unmarshal([]byte(example), &p); err != nil {
		t.Fatal(err)
	}
	p.Target = target
	return p
}

// write stores a test plan in the supplied directory so the runner reads it just as it would a
// user's plan.
func write(t *testing.T, dir string, p Document) {
	t.Helper()
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

// TestWorkflowRetestScope rejects missing and shifted checkpoints. A previous
// visit that only checked the first and last screen cannot stand in for four.
func TestWorkflowRetestScope(t *testing.T) {
	review, err := Load("../../..", "packages/contracts/examples/americano-workflow.v1.7.json")
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	task := review.Plan.Tasks[0]
	for _, workflow := range []*browser.Workflow{nil, {Checkpoints: []int{1, 7}, Matched: 2}, {Checkpoints: []int{1, 4, 5, 7}, Matched: 4}} {
		row := evidence.TaskResult{ID: task.ID, Required: true, Kind: "browser", Browser: "chrome", Steps: len(task.Steps), Audit: true, Workflow: workflow,
			Result: httpcheck.Result{Outcome: "PASS", Expected: 200, Actual: 200}}
		report := evidence.Report{PlanID: review.Plan.ID, Hash: review.Hash, TotalTasks: 1, Verdict: Passed, Results: []evidence.TaskResult{row}}
		writer, err := evidence.Begin(root, review.Hash, "")
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(writer.Finish(&report, "test"), writer.Close()); err != nil {
			t.Fatal(err)
		}
		req := Request{RetestOf: report.RunID, Only: []string{task.ID}, Browser: "chrome"}
		if _, err := retestOrder(root, req, review, map[string]Task{task.ID: task}); !errors.Is(err, evidence.ErrRead) {
			t.Fatal("accepted different workflow", workflow, err)
		}
	}
}

// TestRuleRetestScope checks a saved row against the freshly approved task.
// Even a report with a matching plan hash cannot substitute a different reason.
func TestRuleRetestScope(t *testing.T) {
	review, err := Load("../../..", "packages/contracts/examples/americano-rules.v1.6.json")
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	task := review.Plan.Tasks[1]
	tasks := map[string]Task{}
	for _, item := range review.Plan.Tasks {
		tasks[item.ID] = item
	}
	for _, rule := range []*browser.Rule{
		nil,
		{Case: "boundary", Expected: "stepMismatch", Observed: "stepMismatch"},
		{Case: "invalid", Expected: "invalid", Observed: "stepMismatch"},
	} {
		row := evidence.TaskResult{ID: task.ID, Required: true, Kind: "browser", Browser: "chrome", Steps: len(task.Steps), Audit: true, Rule: rule,
			Result: httpcheck.Result{Outcome: "PASS", Expected: 200, Actual: 200}}
		report := evidence.Report{PlanID: review.Plan.ID, Hash: review.Hash, TotalTasks: len(tasks), Verdict: Passed,
			RetestOf: strings.Repeat("a", 32), Selected: []string{task.ID}, Results: []evidence.TaskResult{row}}
		writer, err := evidence.Begin(root, review.Hash, report.RetestOf)
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(writer.Finish(&report, "test"), writer.Close()); err != nil {
			t.Fatal(err)
		}
		req := Request{RetestOf: report.RunID, Only: report.Selected, Browser: "chrome"}
		if _, err := retestOrder(root, req, review, tasks); !errors.Is(err, evidence.ErrRead) {
			t.Fatal("accepted different check", rule, err)
		}
	}
}

// TestStrictJSON rejects invalid or ambiguous details, including a repeated status and a
// missing required flag.
func TestStrictJSON(t *testing.T) {
	for _, pair := range [][2]string{
		{`"schemaVersion":"1.0"`, `"schemaVersion":"2.0"`}, {`"profile":"espresso"`, `"profile":"other"`},
		{`"required":true`, `"required":null`}, {`,"required":true`, ""},
		{`"required":true`, `"required":true,"required":false`},
		{`"status":200`, `"status":500,"stat\u0075s":200`},
		{`"status":200`, `"Status":200`}, {`"status":200`, `"status":200,"extra":1`},
		{`"timeoutMs":5000`, `"timeoutMs":5001`}, {`"timeoutMs":5000`, `"timeoutMs":0`},
		{`"status":200`, `"status":199`}, {`"status":200`, `"status":600`},
		{`"method":"GET"`, `"method":"POST"`}, {`"kind":"http"`, `"kind":"browser"`},
		{`"dependsOn":[]`, `"dependsOn":null`}, {`"id":"home"`, `"id":"bad\nname"`},
		{"http://localhost:3000", "https://example.invalid:3000"}, {"http://localhost:3000", "HTTP://localhost:3000"},
		{`"path":"/"`, `"path":"/?private-input"`}, {`"path":"/"`, `"path":"/%2F"`},
	} {
		input := strings.Replace(example, pair[0], pair[1], 1)
		if _, err := parse([]byte(input)); err == nil {
			t.Errorf("accepted %q", pair[1])
		}
	}
	for _, bad := range []string{"null", "[", example + example, example + " garbage", strings.Repeat("[", 400), "\xff"} {
		if _, err := parse([]byte(bad)); err == nil {
			t.Error("bad input accepted")
		}
	}
}

// TestCanonicalHash checks that formatting changes keep the fingerprint stable while a
// different promise needs new approval.
func TestCanonicalHash(t *testing.T) {
	r, err := parse([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, []byte(strings.Replace(example, `"schemaVersion":"1.0","planId":"smoke"`, `"planId":"smoke","schemaVersion":"1.0"`, 1)), "", "  "); err != nil {
		t.Fatal(err)
	}
	other, err := parse(formatted.Bytes())
	if err != nil || r.Hash != other.Hash || len(other.Hash) != 64 {
		t.Fatalf("unstable hash: %v", err)
	}
	for _, pair := range [][2]string{{"200", "201"}, {"5000", "4000"}, {"true", "false"}, {"3000", "3001"}, {"home", "other"}} {
		changed, err := parse([]byte(strings.Replace(example, pair[0], pair[1], 1)))
		if err != nil || r.Hash == changed.Hash {
			t.Errorf("did not bind %s: %v", pair[0], err)
		}
	}
}

// TestReadBoundaries tries paths and sizes outside the reader's limits so an unrelated file
// cannot become a plan.
func TestReadBoundaries(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "approved")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, root, fixture(t, "http://localhost:3000"))
	for _, path := range []string{"../plan.json", filepath.Join(root, "plan.json"), "sub/../plan.json", "file.txt", "", "missing.json"} {
		if _, err := Load(dir, path); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
	if _, err := Load("", "plan.json"); err == nil {
		t.Fatal("accepted implicit scope")
	}
	if err := os.WriteFile(filepath.Join(dir, "big.json"), bytes.Repeat([]byte(" "), maxPlanBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, "big.json"); !errors.Is(err, errLimit) {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, "folder.json"); !errors.Is(err, errInput) {
		t.Fatal(err)
	}
	p := fixture(t, "http://localhost:3000")
	for len(p.Tasks) <= maxTasks {
		p.Tasks = append(p.Tasks, p.Tasks[0])
	}
	write(t, dir, p)
	if _, err := Load(dir, "plan.json"); !errors.Is(err, errLimit) {
		t.Fatal(err)
	}
}

// TestInvalidDependencies checks that broken links between steps, such as circular
// prerequisites, fail during review.
func TestInvalidDependencies(t *testing.T) {
	for _, tasks := range [][]Task{
		{{ID: "a"}, {ID: "a"}},
		{{ID: "a", DependsOn: []string{"missing"}}},
		{{ID: "a", DependsOn: []string{"a"}}},
		{{ID: "a"}, {ID: "b", DependsOn: []string{"a", "a"}}},
		{{ID: "a", DependsOn: []string{"b"}}, {ID: "b", DependsOn: []string{"a"}}},
	} {
		if _, err := schedule(tasks); !errors.Is(err, errGraph) {
			t.Errorf("got %v", err)
		}
	}
}

// TestApprovalBeforeNetwork counts requests and expects zero when approval is missing or
// mismatched.
func TestApprovalBeforeNetwork(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { count.Add(1) }))
	defer server.Close()
	dir := t.TempDir()
	p := fixture(t, server.URL)
	write(t, dir, p)
	r, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	// Test the same plan with one specific combination of address and approval.
	run := func(target, hash string) error {
		_, err := Run(t.Context(), Request{Root: dir, File: "plan.json", Target: target, Approved: hash})
		return err
	}
	if run(server.URL, "") == nil || run("", r.Hash) == nil || run(server.URL+"/", r.Hash) == nil || run(server.URL, "wrong") == nil {
		t.Fatal("invalid scope accepted")
	}
	p.Tasks[0].Expect.Status = 201
	write(t, dir, p)
	if run(server.URL, r.Hash) == nil {
		t.Fatal("stale authorization accepted")
	}
	unsafe := p.Tasks[0]
	unsafe.ID = "second"
	unsafe.Path = "//outside.invalid"
	p.Tasks = append(p.Tasks, unsafe)
	write(t, dir, p)
	if err := run(server.URL, r.Hash); err == nil || err.Error() != "TARGET_DENIED" {
		t.Errorf("got %v", err)
	}
	if count.Load() != 0 {
		t.Fatal("network during preview or denied run")
	}
}

// TestExecutionOrderAndBlocking makes one prerequisite fail and checks that dependent work is
// blocked while independent checks can still run.
func TestExecutionOrderAndBlocking(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/fail" {
			http.Error(w, "private-input", 503)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	p := fixture(t, srv.URL)
	dir := t.TempDir()
	// Make a required task with the listed prerequisites for the ordering test.
	task := func(id string, depends []string) Task {
		task := p.Tasks[0]
		task.ID = id
		task.Path = "/" + id
		task.DependsOn = depends
		return task
	}
	p.Tasks = []Task{task("child", []string{"fail"}), task("fail", []string{"first"}), task("first", []string{}), task("other", []string{})}
	write(t, dir, p)
	r, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := Run(t.Context(), Request{Root: dir, File: "plan.json", Target: srv.URL, Approved: r.Hash})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(paths, []string{"/first", "/fail", "/other"}) || report.Verdict != NotReady || len(report.Results) != 4 {
		t.Fatalf("paths %v report %+v", paths, report)
	}
	if report.Results[2].Code != "PREREQUISITE_FAILED" || report.Results[2].Outcome != "BLOCKED" || report.Results[3].Outcome != "PASS" {
		t.Fatal(report)
	}
}

// TestCancellationAndTimeout uses a slow local reply to tell a cancelled run apart from an
// expired deadline.
func TestCancellationAndTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	p := fixture(t, srv.URL)
	p.Tasks[0].TimeoutMS = 40
	write(t, dir, p)
	r, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	canceled, stop := context.WithCancel(t.Context())
	stop()
	for _, tc := range []struct {
		ctx  context.Context
		want string
	}{{canceled, "CANCELLED"}, {t.Context(), "TEST_TIMEOUT"}} {
		report, err := Run(tc.ctx, Request{Root: dir, File: "plan.json", Target: srv.URL, Approved: r.Hash})
		if err != nil || report.Verdict != Incomplete || report.Results[0].Code != tc.want {
			t.Errorf("error %v report %+v", err, report)
		}
	}
}

// TestVerdictPrecedence checks which result wins when several checks disagree. A required
// failure carries more weight than an optional failure.
func TestVerdictPrecedence(t *testing.T) {
	// Isolate one outcome and its importance when comparing overall decisions.
	result := func(required bool, outcome string) evidence.TaskResult {
		var row evidence.TaskResult
		row.Required = required
		row.Outcome = outcome
		return row
	}
	pass, fail, blocked, optional := result(true, "PASS"), result(true, "FAIL"), result(true, "BLOCKED"), result(false, "FAIL")
	for _, tc := range []struct {
		rows []evidence.TaskResult
		want string
	}{
		{[]evidence.TaskResult{pass}, Passed}, {[]evidence.TaskResult{pass, optional}, ReviewNeeded}, {[]evidence.TaskResult{result(false, "PASS")}, ReviewNeeded},
		{[]evidence.TaskResult{blocked, optional}, Incomplete}, {[]evidence.TaskResult{optional, blocked, fail}, NotReady},
	} {
		if v := verdict(tc.rows); v != tc.want {
			t.Errorf("%s, want %s", v, tc.want)
		}
	}
}

// TestCancelledRunPreservesCompletedResults cancels during a later check and verifies the
// earlier result survives in the saved report.
func TestCancelledRunPreservesCompletedResults(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 2 {
			cancel()
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	p := fixture(t, srv.URL)
	for _, id := range []string{"interrupted", "pending"} {
		task := p.Tasks[0]
		task.ID = id
		p.Tasks = append(p.Tasks, task)
	}
	write(t, dir, p)
	review, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Root: dir, File: "plan.json", Target: srv.URL, Approved: review.Hash, Save: true, Version: "test"}
	report, err := Run(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := evidence.Read(root, report.RunID)
	if closeErr := root.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	if calls.Load() != 2 || saved.Verdict != Incomplete || len(saved.Results) != 3 || saved.Results[0].Outcome != "PASS" ||
		saved.Results[1].Code != "CANCELLED" || saved.Results[2].Outcome != "BLOCKED" || saved.Results[2].Code != "CANCELLED" {
		t.Fatalf("incorrect cancellation evidence %+v", saved)
	}
}

// TestSavePreflightBeforeRequests makes evidence storage unavailable and verifies the runner
// stops before contacting the app.
func TestSavePreflightBeforeRequests(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer srv.Close()
	dir := t.TempDir()
	write(t, dir, fixture(t, srv.URL))
	req := Request{Root: dir, File: "plan.json", Target: srv.URL, Approved: "wrong", Save: true}
	if _, err := Run(t.Context(), req); err == nil {
		t.Fatal("accepted bad approval")
	}
	path := filepath.Join(dir, ".brewqa")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("unauthorized write")
	}
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	review, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	req.Approved = review.Hash
	if _, err := Run(t.Context(), req); !errors.Is(err, evidence.ErrWrite) || calls.Load() != 0 {
		t.Fatal("failed save preflight did not block requests", err)
	}
}
