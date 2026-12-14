package plan

import (
	"context"
	"errors"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

const (
	runBudget    = 30 * time.Second
	Passed       = "PASSED CHECKED SCOPE"
	ReviewNeeded = "REVIEW"
	Incomplete   = "INCOMPLETE"
	NotReady     = "NOT READY"
)

type TaskResult struct {
	ID       string `json:"id"`
	Required bool   `json:"required"`
	httpcheck.Result
}

type Report struct {
	PlanID  string       `json:"planId"`
	Hash    string       `json:"sha256"`
	Verdict string       `json:"verdict"`
	Results []TaskResult `json:"results"`
}

// Run reads a fresh snapshot, validates every task and checks approval before
// the first request. Never reopen the file or accept caller-mutated tasks.
func Run(parent context.Context, dir, name, target, approved string) (Report, error) {
	if approved == "" || target == "" {
		return Report{}, errors.New("APPROVAL_REQUIRED")
	}
	review, err := Load(dir, name)
	if err != nil {
		return Report{}, err
	}
	if target != review.Plan.Target || approved != review.Hash {
		return Report{}, errors.New("APPROVAL_MISMATCH")
	}
	ctx, cancel := context.WithTimeout(parent, runBudget)
	defer cancel()
	tasks := make(map[string]Task, len(review.Order))
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
	}
	report := Report{PlanID: review.Plan.ID, Hash: approved}
	passed := map[string]bool{}
	for _, id := range review.Order {
		task := tasks[id]
		result := check(ctx, target, task, passed)
		passed[id] = result.Outcome == "PASS"
		report.Results = append(report.Results, TaskResult{ID: id, Required: *task.Required, Result: result})
	}
	report.Verdict = verdict(report.Results)
	return report, nil
}

func check(ctx context.Context, target string, t Task, passed map[string]bool) httpcheck.Result {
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
	return httpcheck.Run(taskCtx, target, t.Path, t.Expect.Status)
}

func verdict(results []TaskResult) string {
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
