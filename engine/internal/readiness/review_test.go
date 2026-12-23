package readiness

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// put writes invented inputs only inside the test's disposable workspace.
func put(t *testing.T, dir, file string, body []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), body, 0600); err != nil {
		t.Fatal(err)
	}
}

// example reads a tracked fixture such as the audited four-screen journey.
func example(t *testing.T, file string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", file))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// syntheticRun writes a consistent sample summary for one real plan shape.
// Actual browser and application results are exercised by the CLI tests.
// No copy of an executable, password or screenshot is present in this root.
func syntheticRun(t *testing.T, dir, file string) Run {
	t.Helper()
	original := "packages/contracts/examples/" + file
	review, err := plan.Load("../../..", original)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, file, example(t, original))
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	writer, err := evidence.Begin(root, review.Hash, "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	}()
	saved := evidence.Report{PlanID: review.Plan.ID, Hash: review.Hash, TotalTasks: len(review.Order), Verdict: plan.Passed}
	tasks := map[string]plan.Task{}
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
	}
	for _, id := range review.Order {
		task := tasks[id]
		row := evidence.TaskResult{ID: id, Required: *task.Required, Kind: task.Kind, Audit: task.Audit, Steps: len(task.Steps),
			Result: httpcheck.Result{Outcome: "PASS", Expected: task.Expect.Status, Actual: task.Expect.Status, ExitCode: task.Expect.ExitCode}}
		if task.Kind == "browser" {
			row.Browser = "chrome"
			row.Rule = browser.NewRule(task.RuleCase, task.Steps)
			if row.Rule != nil {
				row.Rule.Observed = row.Rule.Expected
			}
			row.Workflow = browser.NewWorkflow(task.ErrorTestID, task.Steps)
			if row.Workflow != nil {
				row.Workflow.Matched = len(row.Workflow.Checkpoints)
			}
		}
		if err := writer.Record(row); err != nil {
			t.Fatal(err)
		}
		saved.Results = append(saved.Results, row)
	}
	if err := writer.Finish(&saved, "test"); err != nil {
		t.Fatal(err)
	}
	return Run{Plan: file, ID: saved.RunID}
}

// TestFullLocalReview supplies every local category and then changes one
// input. Even the clean combination requires an independent release decision.
func TestFullLocalReview(t *testing.T) {
	dir := t.TempDir()
	runs := []Run{
		syntheticRun(t, dir, "americano-app.v1.3.json"),
		syntheticRun(t, dir, "americano-rules.v1.6.json"),
		syntheticRun(t, dir, "americano-workflow.v1.7.json"),
	}
	put(t, dir, "private-input.ts", []byte("export const label = 'private-input'"))
	put(t, dir, "app.js", []byte("export const price = 1"))
	put(t, dir, "package.json", []byte(`{"dependencies":{"private-input":"1"}}`))
	put(t, dir, "controls.json", example(t, "fixtures/security/controls.json"))
	put(t, dir, "audit.json", []byte(`{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0,"critical":0,"high":0,"moderate":0,"low":0,"info":0}}}`))
	inputs := []security.Input{
		{Kind: "source", Path: "private-input.ts"}, {Kind: "bundle", Path: "app.js"}, {Kind: "manifest", Path: "package.json"},
		{Kind: "controls", Path: "controls.json"}, {Kind: "audit", Path: "audit.json"},
	}
	r, err := Inspect(t.Context(), dir, runs, inputs, security.Expectations{Limit: 2})
	if err != nil || r.Verdict != plan.ReviewNeeded || len(r.Missing) != 0 || len(r.Blockers) != 0 || len(r.Review) != 0 ||
		len(r.Manual) == 0 || len(r.Checked) != 20 || r.SecurityCoverage != (security.Coverage{Total: 5, Evaluated: 5}) {
		t.Fatalf("incomplete example: %v %+v", err, r)
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"private-input", runs[0].ID, runs[1].Plan, "127.0.0.1", "menu-checks", "tasting-groups", "compile"} {
		if strings.Contains(r.Text()+string(data), private) {
			t.Fatal("private evidence disclosed")
		}
	}
	put(t, dir, "private-input.ts", []byte("password: "+"\"private-input-value\""))
	r, err = Inspect(t.Context(), dir, runs, inputs, security.Expectations{Limit: 2})
	if err != nil || r.Verdict != plan.ReviewNeeded || len(r.Review) != 1 || r.Review[0].Next == "" || strings.Contains(r.Text(), "private-input") {
		t.Fatal("credential warning lost or overstated")
	}
	put(t, dir, "audit.json", example(t, "fixtures/security/audit.json"))
	put(t, dir, runs[0].Plan, []byte("{}"))
	r, err = Inspect(t.Context(), dir, runs, inputs, security.Expectations{Limit: 2})
	if err != nil || r.Verdict != plan.NotReady || len(r.Blockers) != 1 || len(r.Missing) != 3 || len(r.Review) != 1 {
		t.Fatal("a damaged plan or warning hid a blocker")
	}
}

// TestIncompleteAndOptional keeps a required interruption separate from an
// optional failure. Neither result supplies evidence for a successful run.
func TestIncompleteAndOptional(t *testing.T) {
	var r Report
	covered := map[string]bool{}
	r.includeRun(1, evidence.Report{TotalTasks: 4, Results: []evidence.TaskResult{
		{Required: false, Result: httpcheck.Result{Outcome: "FAIL", Code: "STATUS_MISMATCH"}},
		{Required: true, Kind: "start", Result: httpcheck.Result{Outcome: "BLOCKED", Code: "TARGET_BUSY"}},
		{Required: false, Result: httpcheck.Result{Outcome: "ERROR", Code: "CANCELLED"}},
		{Required: true, Browser: "chrome", Result: httpcheck.Result{Outcome: "ERROR", Code: "BROWSER_PROFILE_CLEANUP", Expected: 200, Actual: 200}},
	}}, covered)
	r.finish()
	if r.Verdict != plan.Incomplete || len(r.Missing) != 3 || len(r.Review) != 1 || len(covered) != 0 ||
		!strings.Contains(r.Missing[2].Evidence, "temporary browser profile") || r.Missing[2].Next == "" {
		t.Fatal(r)
	}
}

// TestControlPriority demonstrates why one status code cannot clear a release.
// Access for another user needs attention even with a missing owner result.
func TestControlPriority(t *testing.T) {
	dir := t.TempDir()
	data := string(example(t, "fixtures/security/controls.json"))
	data = strings.Replace(data, `"owner": 200`, `"owner": 503`, 1)
	data = strings.Replace(data, `"other": 403`, `"other": 200`, 1)
	data = strings.Replace(data, `"boundSamples": 2`, `"boundSamples": 1`, 1)
	data = strings.Replace(data, `"afterReset": 200`, `"afterReset": 429`, 1)
	put(t, dir, "observations.json", []byte(data))
	r, err := Inspect(t.Context(), dir, nil, []security.Input{{Kind: "controls", Path: "observations.json"}}, security.Expectations{Limit: 2})
	if err != nil || r.Verdict != plan.NotReady || len(r.Blockers) != 2 || len(r.Review) != 1 ||
		r.SecurityCoverage != (security.Coverage{Total: 5, Incomplete: 1, WithWarnings: 1, NotRequested: 4}) ||
		r.Blockers[0].Area != "query" || r.Blockers[1].Area != "authorization" || r.Review[0].Area != "rateLimit" ||
		!strings.Contains(r.Text(), "could not be compared") {
		t.Fatal("mixed findings lost their severity or the missing access evidence")
	}
}

// TestReadinessBounds rejects an excessive list or interrupted review before
// it can publish a partial result as complete.
func TestReadinessBounds(t *testing.T) {
	dir := t.TempDir()
	if _, err := Inspect(t.Context(), dir, make([]Run, 9), nil, security.Expectations{}); err == nil {
		t.Fatal("too many reports")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if r, err := Inspect(ctx, dir, []Run{{Plan: "sample.json", ID: strings.Repeat("a", 32)}}, nil, security.Expectations{}); err == nil || r != nil {
		t.Fatal("ignored cancellation")
	}
}
