package plan

// A retest repeats selected checks using the same approved expectations. For example, a saved
// failure on the account page may also require repeating sign-in.

import (
	"errors"
	"os"
	"slices"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
)

// errSelection identifies a selection that cannot be replayed, such as a task missing from the
// saved run.
var errSelection = errors.New("INVALID_RETEST_SELECTION")

// RetestOrder lists the checks a person will approve, without starting a run.
// For example, choosing the cart also includes the home page it depends on.
// RunRoot checks the saved run and the plan again after the person decides.
func (review Review) RetestOrder(root *os.Root, req Request) ([]string, error) {
	tasks := make(map[string]Task, len(review.Plan.Tasks))
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
	}
	return retestOrder(root, req, review, tasks)
}

// retestOrder matches the previous report to the current plan and browser. A changed
// expectation requires a new full run.
// Rebuild the scope from the freshly approved plan. Prior results establish
// membership only. They can never supply a request, an assertion or a pass.
func retestOrder(root *os.Root, req Request, review Review, tasks map[string]Task) ([]string, error) {
	if req.RetestOf == "" || len(req.Only) == 0 || len(req.Only) > len(tasks) {
		return nil, errSelection
	}
	prior, err := evidence.Read(root, req.RetestOf)
	if err != nil {
		return nil, err
	}
	available, err := matchSaved(prior, review, tasks, req.Browser)
	if err != nil {
		return nil, err
	}
	for _, id := range req.Only {
		if !available[id] {
			return nil, errSelection
		}
	}
	return subset(review.Order, tasks, req.Only)
}

// matchSaved verifies the plan identity, selected tasks and original assertions
// for both retests and offline reviews. Changing even one expected status
// prevents an older run from speaking for the new plan.
func matchSaved(prior evidence.Report, review Review, tasks map[string]Task, browserID string) (map[string]bool, error) {
	var err error
	if prior.Hash != review.Hash || prior.PlanID != review.Plan.ID || prior.TotalTasks != len(tasks) {
		return nil, errors.New("RUN_PLAN_MISMATCH")
	}
	original := review.Order
	if prior.RetestOf != "" {
		original, err = subset(review.Order, tasks, prior.Selected)
		if err != nil {
			return nil, evidence.ErrRead
		}
	}
	if len(prior.Results) != len(original) || prior.Verdict != verdict(prior.Results) {
		return nil, evidence.ErrRead
	}
	available := make(map[string]bool, len(original))
	for i, id := range original {
		row, task := prior.Results[i], tasks[id]
		var browserName, kind string
		if task.Kind == "browser" {
			browserName = browserID
		}
		if review.Plan.Suite() {
			kind = task.Kind
		}
		rule := browser.NewRule(task.RuleCase, task.Steps)
		if (rule == nil) != (row.Rule == nil) || rule != nil && (rule.Case != row.Rule.Case || rule.Expected != row.Rule.Expected) {
			return nil, evidence.ErrRead
		}
		workflow := browser.NewWorkflow(task.ErrorTestID, task.Steps)
		if (workflow == nil) != (row.Workflow == nil) || workflow != nil && !slices.Equal(workflow.Checkpoints, row.Workflow.Checkpoints) {
			return nil, evidence.ErrRead
		}
		if row.Audit != task.Audit || row.Capture != (task.Visual != nil) || row.Kind != kind || row.ID != id || row.Expected != task.Expect.Status || row.Required != *task.Required || row.Steps != len(task.Steps) || row.Browser != browserName {
			return nil, evidence.ErrRead
		}
		available[id] = true
	}
	return available, nil
}

// subset adds all steps needed by the selection and keeps their original order. Two pages
// sharing one startup step start the app only once.
// A reverse pass over the topological order includes all prerequisites once,
// even when multiple selected tasks share a dependency.
func subset(order []string, tasks map[string]Task, selected []string) ([]string, error) {
	if len(selected) == 0 || len(selected) > len(order) {
		return nil, errSelection
	}
	keep := make(map[string]bool, len(order))
	for _, id := range selected {
		if _, exists := tasks[id]; !exists || keep[id] {
			return nil, errSelection
		}
		keep[id] = true
	}
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		if keep[id] {
			for _, dep := range tasks[id].DependsOn {
				keep[dep] = true
			}
		}
	}
	var scope []string
	for _, id := range order {
		if keep[id] {
			scope = append(scope, id)
		}
	}
	return scope, nil
}
