package plan

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

const (
	runBudget    = 30 * time.Second
	Passed       = "PASSED CHECKED SCOPE"
	ReviewNeeded = "REVIEW"
	Incomplete   = "INCOMPLETE"
	NotReady     = "NOT READY"
)

type Request struct {
	Root, File, Target, Approved string
	Profile, Browser             string
	Save                         bool
	Version                      string
	RetestOf                     string
	Only                         []string
}

// Run reads a fresh snapshot, validates every task and checks approval before
// the first request. Never reopen the file or accept caller-mutated tasks.
func Run(parent context.Context, req Request) (report evidence.Report, err error) {
	if req.Approved == "" || req.Target == "" {
		return report, errors.New("APPROVAL_REQUIRED")
	}
	root, err := os.OpenRoot(req.Root)
	if err != nil {
		return report, errInput
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = errors.New("ROOT_CLOSE_ERROR")
		}
	}()
	return RunRoot(parent, root, req, nil)
}

// RunRoot executes in an already pinned workspace. The optional callback sees
// completed, redacted results only and must not block the scheduler.
func RunRoot(parent context.Context, root *os.Root, req Request, progress func(evidence.TaskResult)) (report evidence.Report, err error) {
	if req.Approved == "" || req.Target == "" {
		return report, errors.New("APPROVAL_REQUIRED")
	}
	review, err := LoadRoot(root, req.File)
	if err != nil {
		return report, err
	}
	if req.Target != review.Plan.Target || req.Approved != review.Hash {
		return report, errors.New("APPROVAL_MISMATCH")
	}
	if req.Profile == "" {
		req.Profile = "espresso"
	}
	if req.Profile != review.Plan.Profile || (req.Profile == "americano" && !browser.Supported(req.Browser)) ||
		(req.Profile == "espresso" && req.Browser != "") {
		return report, errors.New("PROFILE_SCOPE_MISMATCH")
	}
	tasks := make(map[string]Task, len(review.Order))
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
	}
	order := review.Order
	if req.RetestOf != "" || len(req.Only) != 0 {
		order, err = retestOrder(root, req, review, tasks)
		if err != nil {
			return report, err
		}
	}
	report = evidence.Report{
		PlanID: review.Plan.ID, Hash: review.Hash, TotalTasks: len(tasks),
		RetestOf: req.RetestOf, Selected: req.Only,
	}
	var writer *evidence.Writer
	if req.Save {
		writer, err = evidence.Begin(root, review.Hash, req.RetestOf)
		if err != nil {
			return evidence.Report{}, err
		}
		defer func() {
			if closeErr := writer.Close(); closeErr != nil && err == nil {
				err = closeErr
			}
		}()
	}
	if err := execute(parent, req, tasks, order, writer, &report, progress); err != nil {
		return evidence.Report{}, err
	}
	if writer != nil {
		if err := writer.Finish(&report, req.Version); err != nil {
			return evidence.Report{}, err
		}
	}
	return report, nil
}

func execute(parent context.Context, req Request, tasks map[string]Task, order []string, writer *evidence.Writer, report *evidence.Report, progress func(evidence.TaskResult)) error {
	ctx, cancel := context.WithTimeout(parent, runBudget)
	defer cancel()
	passed := map[string]bool{}
	for _, id := range order {
		task := tasks[id]
		row := evidence.TaskResult{ID: id, Required: *task.Required, Browser: req.Browser, Steps: len(task.Steps)}
		row.Result = check(ctx, req.Target, task, passed, &row)
		passed[id] = row.Outcome == "PASS"
		report.Results = append(report.Results, row)
		if progress != nil {
			progress(row)
		}
		if writer != nil {
			if err := writer.Record(row); err != nil {
				return err
			}
		}
	}
	report.Verdict = verdict(report.Results)
	return nil
}

func check(ctx context.Context, target string, t Task, passed map[string]bool, row *evidence.TaskResult) httpcheck.Result {
	blocked := httpcheck.Result{Outcome: "BLOCKED", Expected: t.Expect.Status}
	if ctx.Err() != nil {
		blocked.Code = "CANCELLED"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			blocked.Code = "RUN_TIMEOUT"
		}
		return blocked
	}
	for _, id := range t.DependsOn {
		if !passed[id] {
			blocked.Code = "PREREQUISITE_FAILED"
			return blocked
		}
	}
	taskCtx, cancel := context.WithTimeout(ctx, time.Duration(t.TimeoutMS)*time.Millisecond)
	defer cancel()
	var result httpcheck.Result
	if t.Kind == "browser" {
		result, row.FailedStep = browser.Run(taskCtx, row.Browser, target, t.Path, t.Assets, t.Steps)
	} else {
		result = httpcheck.Run(taskCtx, target, t.Path, t.Expect.Status)
	}
	if result.Code == "TEST_TIMEOUT" && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		result.Code = "RUN_TIMEOUT"
	}
	return result
}

func verdict(results []evidence.TaskResult) string {
	hasRequired := false
	v := Passed
	for _, r := range results {
		hasRequired = hasRequired || r.Required
		if r.Outcome == "PASS" {
			continue
		}
		if r.Required && r.Outcome == "FAIL" {
			return NotReady
		}
		if r.Required || r.Code == "CANCELLED" || r.Code == "RUN_TIMEOUT" {
			v = Incomplete
		} else if v == Passed {
			v = ReviewNeeded
		}
	}
	if !hasRequired && v == Passed {
		return ReviewNeeded
	}
	return v
}
