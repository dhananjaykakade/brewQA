package plan

// Both the terminal and an assistant use this runner. A person chooses the project, local
// address and approved fingerprint before any test requests are sent.

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

const (
	// runBudget gives a basic run thirty seconds across all its checks.
	runBudget = 30 * time.Second
	// Passed means the required checks succeeded within the reviewed scope.
	Passed = "PASSED CHECKED SCOPE"
	// ReviewNeeded calls attention to optional problems or a lack of required checks.
	ReviewNeeded = "REVIEW"
	// Incomplete means the run lacks sufficient results to confirm success.
	Incomplete = "INCOMPLETE"
	// NotReady means a required check ran and failed its expectation.
	NotReady = "NOT READY"
)

// Request collects choices for one run, including the approved plan, extra permissions and any
// selected retests.
type Request struct {
	// Permissions records which extra actions the operator allowed for this run.
	Permissions
	// Node points to the trusted local Node program for approved builds or startup.
	Node string
	// Root and File identify the workspace and plan. Target and Approved must match its preview.
	Root, File, Target, Approved string
	// Profile must match the plan. Browser selects a supported browser for page interactions.
	Profile, Browser string
	// Save asks for a new local report that can later be used for a retest.
	Save bool
	// Version records which version of BrewQA produced the evidence.
	Version string
	// RetestOf identifies a saved report when the user asks to repeat selected checks.
	RetestOf string
	// Recording identifies an approved sequence, for example milk before decaf.
	Recording string
	// Only lists the checks to repeat. Their prerequisites are added automatically.
	Only []string
	// An explicit CLI request for transient metadata on already approved audits.
	Forms map[string]browser.FormInventory `json:"-"`
	// Suggest adds review-only examples to the local field list. It never edits the plan.
	Suggest bool `json:"-"`
	// Set only by the local benchmark. Plans and MCP inputs cannot opt in.
	SampleBrowser browser.Sampler `json:"-"`
}

// Run reads a fresh snapshot, validates every task and checks approval before
// the first request. Never reopen the file or accept caller-mutated tasks.
//
// An approval for yesterday's file fails when a required status has since changed.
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
//
// For example, a progress display may count finished steps while a later one is still running.
func RunRoot(parent context.Context, root *os.Root, req Request, progress func(evidence.TaskResult)) (report evidence.Report, err error) {
	if req.Approved == "" || req.Target == "" {
		return report, errors.New("APPROVAL_REQUIRED")
	}
	review, err := LoadRoot(root, req.File)
	if err != nil {
		return report, err
	}
	var replay []browser.Gesture
	if req.Recording != "" || review.Plan.SchemaVersion == "1.8" {
		preview, actions, err := expandRecording(root, &review, req.Recording)
		if err != nil {
			return report, err
		}
		// Keep replay limited to the reviewed actions. A new inventory of the
		// surrounding form, for example, needs its own approved visit.
		if req.Forms != nil || req.Suggest || req.Permissions != (Permissions{}) || req.Node != "" {
			return report, errors.New("RECORDING_SCOPE_DENIED")
		}
		if req.Browser != preview.Browser {
			return report, errors.New("RECORDING_BROWSER_MISMATCH")
		}
		replay = actions
	}
	if req.Target != review.Plan.Target || req.Approved != review.Hash {
		return report, errors.New("APPROVAL_MISMATCH")
	}
	if req.Profile == "" {
		req.Profile = "espresso"
	}
	tasks := make(map[string]Task, len(review.Order))
	hasBrowser := false
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
		hasBrowser = hasBrowser || task.Kind == "browser"
	}
	if req.Profile != review.Plan.Profile || (hasBrowser && !browser.Supported(req.Browser)) || (!hasBrowser && req.Browser != "") {
		return report, errors.New("PROFILE_SCOPE_MISMATCH")
	}
	order := review.Order
	if req.RetestOf != "" || len(req.Only) != 0 {
		order, err = retestOrder(root, req, review, tasks)
		if err != nil {
			return report, err
		}
	}
	execution, err := prepare(root, req, tasks, order, review.Plan)
	if err != nil {
		return report, err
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
	execution.writer = writer
	execution.replay = replay
	err = execution.execute(parent, req, tasks, order, &report, progress)
	if execution.app.Close() != nil {
		return evidence.Report{}, errors.New("CLEANUP_FAILED")
	}
	if err != nil {
		return evidence.Report{}, err
	}
	if writer != nil {
		if err := writer.Finish(&report, req.Version); err != nil {
			return evidence.Report{}, err
		}
	}
	return report, nil
}

// execute walks the approved order and records one result per step. A failed prerequisite
// blocks the checks that need it.
func (e execution) execute(parent context.Context, req Request, tasks map[string]Task, order []string, report *evidence.Report, progress func(evidence.TaskResult)) error {
	budget := runBudget
	if e.suite {
		budget = 210 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()
	passed := map[string]bool{}
	for _, id := range order {
		task := tasks[id]
		row := evidence.TaskResult{ID: id, Required: *task.Required, Steps: len(task.Steps)}
		if task.Kind == "browser" {
			row.Browser = req.Browser
			row.Audit = task.Audit
			row.Capture = task.Visual != nil
			row.Rule = browser.NewRule(task.RuleCase, task.Steps)
			row.Workflow = browser.NewWorkflow(task.ErrorTestID, task.Steps)
		}
		if e.suite {
			row.Kind = task.Kind
		}
		row.Result = e.check(ctx, req.Target, task, passed, &row)
		passed[id] = row.Outcome == "PASS"
		report.Results = append(report.Results, row)
		if progress != nil {
			progress(row)
		}
		if e.writer != nil {
			if err := e.writer.Record(row); err != nil {
				return err
			}
		}
	}
	report.Verdict = verdict(report.Results)
	return nil
}

// check routes each task to the relevant checker. Starting the app and reading a page have
// different success conditions.
func (e execution) check(ctx context.Context, target string, t Task, passed map[string]bool, row *evidence.TaskResult) httpcheck.Result {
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
	if !e.app.Alive() {
		blocked.Code = "APP_EXITED"
		return blocked
	}
	taskCtx, cancel := context.WithTimeout(ctx, time.Duration(t.TimeoutMS)*time.Millisecond)
	defer cancel()
	var result httpcheck.Result
	switch t.Kind {
	case "build":
		result = e.app.Build(taskCtx, t.ID)
	case "start":
		result = e.app.Start(taskCtx, t.ID, t.Path)
	case "api", "login", "logout":
		result = e.session.Run(taskCtx, target, t.apiCall())
	case "browser":
		result = e.browserCheck(taskCtx, target, t, row)
	default:
		result = httpcheck.Run(taskCtx, target, t.Path, t.Expect.Status)
	}
	if result.Code == "TEST_TIMEOUT" && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		result.Code = "RUN_TIMEOUT"
	}
	return result
}

// browserCheck collects browser findings, including any requested local form inventory. A
// screenshot mismatch can fail an otherwise successful page check.
func (e execution) browserCheck(ctx context.Context, target string, t Task, row *evidence.TaskResult) httpcheck.Result {
	start := time.Now()
	observe := browser.Observation{Audit: t.Audit, Capture: t.Visual != nil, Sample: e.sampleBrowser}
	observe.CollectForms = t.Audit && e.forms != nil
	observe.Suggest = observe.CollectForms && e.suggest
	observe.Journey = e.journey
	observe.Rule = row.Rule
	observe.ErrorTestID = t.ErrorTestID
	observe.Replay = e.replay
	observe.AllowSubmit = e.allowSubmit
	result, step := browser.Observe(ctx, row.Browser, target, t.Path, t.Assets, t.Steps, &observe)
	if observe.Forms != nil {
		e.forms[t.ID] = *observe.Forms
	}
	row.FailedStep = step
	if row.Workflow != nil {
		row.Workflow.Matched = observe.Matched
	}
	// A deadline can interrupt the very last comparison. Never count a partial
	// reading as evidence that the app rejected the answer.
	if row.Rule != nil && step != 0 && result.Outcome != "FAIL" {
		row.Rule.Observed = "notChecked"
	}
	row.Issues = observe.Issues
	if t.Visual == nil || len(observe.PNG) == 0 || result.Outcome != "PASS" && result.Outcome != "FAIL" {
		return result
	}
	meta, shot, diff, err := visual.Render(ctx, observe.PNG, e.baselines[t.ID], *t.Visual)
	if err != nil {
		if result.Outcome == "PASS" {
			result.Outcome, result.Code = "ERROR", "SCREENSHOT_INVALID"
			if errors.Is(err, context.DeadlineExceeded) {
				result.Code = "TEST_TIMEOUT"
			}
			if errors.Is(err, context.Canceled) {
				result.Code = "CANCELLED"
			}
		}
	} else if err := e.writer.Images(shot, diff); err != nil {
		if result.Outcome == "PASS" {
			result.Outcome, result.Code = "ERROR", "SCREENSHOT_WRITE_FAILED"
		}
	} else {
		row.Visual = &meta
		if result.Outcome == "PASS" && meta.Mismatch() {
			result.Outcome, result.Code = "FAIL", "VISUAL_MISMATCH"
		}
	}
	result.DurationMS = time.Since(start).Milliseconds()
	return result
}

// verdict turns the individual outcomes into one summary. A failed required check means NOT
// READY, while an unfinished required check alone means INCOMPLETE.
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
