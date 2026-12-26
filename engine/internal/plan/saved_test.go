package plan

import (
	"os"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// TestSavedOutcomeConsistency writes a real checksum for each invented
// contradiction. Consistent bytes alone cannot prove a page comparison passed.
func TestSavedOutcomeConsistency(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, fixture(t, "http://127.0.0.1:4173"))
	review, err := Load(dir, "plan.json")
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, change := range []func(*evidence.Report){
		func(r *evidence.Report) { r.Results[0].Actual = 404 },
		func(r *evidence.Report) { r.Results[0].Code = "STATUS_MISMATCH" },
		func(r *evidence.Report) { r.Results[0].DurationMS = -1 },
		func(r *evidence.Report) { r.Results[0].Outcome = "unknown" },
		func(r *evidence.Report) { r.Results[0].Required = false },
		func(r *evidence.Report) { r.Results = nil },
		func(r *evidence.Report) { r.Selected = []string{"home"} },
		func(r *evidence.Report) { r.Verdict = NotReady },
	} {
		writer, err := evidence.Begin(root, review.Hash, "")
		if err != nil {
			t.Fatal(err)
		}
		r := evidence.Report{PlanID: review.Plan.ID, Hash: review.Hash, TotalTasks: 1, Verdict: Passed, Results: []evidence.TaskResult{
			{ID: "home", Required: true, Result: httpcheck.Result{Expected: 200, Actual: 200, Outcome: "PASS"}},
		}}
		change(&r)
		err = writer.Finish(&r, "test")
		if closeErr := writer.Close(); err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
		if _, err := ReadSaved(root, "plan.json", r.RunID, ""); err == nil {
			t.Fatal("accepted contradictory result")
		}
	}
	exit := 1
	row := evidence.TaskResult{Kind: "build", Result: httpcheck.Result{Outcome: "PASS", ExitCode: &exit}}
	if consistentResult(row) {
		t.Fatal("accepted nonzero build exit")
	}
}
