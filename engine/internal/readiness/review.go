package readiness

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// MaxRuns bounds the number of plans and saved summaries read together.
const MaxRuns = 8

// Run pairs a saved ID with the original plan and, only for a replay, the
// recording that fixed its action order. These references stay local.
type Run struct {
	Plan      string
	ID        string
	Recording string
}

// Inspect compares up to eight named runs and a bounded set of security files.
// Selecting just the root gives a starting checklist without discovering files.
func Inspect(ctx context.Context, dir string, runs []Run, inputs []security.Input, limit int) (*Report, error) {
	seen := map[string]bool{}
	if len(runs) > MaxRuns || (len(inputs) == 0 && limit != 0) {
		return nil, errors.New("READINESS_SCOPE_INVALID")
	}
	for _, run := range runs {
		if run.Plan == "" || run.ID == "" || seen[run.ID] {
			return nil, errors.New("READINESS_SCOPE_INVALID")
		}
		seen[run.ID] = true
	}
	root, err := security.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	report, err := inspectRoot(ctx, root, runs, inputs, limit)
	if closeErr := root.Close(); closeErr != nil {
		return nil, errors.New("ROOT_CLOSE_ERROR")
	}
	if ctx.Err() != nil {
		return nil, errors.New("INSPECTION_INTERRUPTED")
	}
	return report, err
}

// inspectRoot keeps all reads below the same folder. A damaged summary adds a
// gap while a confirmed failure in a different run remains a blocker.
func inspectRoot(ctx context.Context, root *os.Root, runs []Run, inputs []security.Input, limit int) (*Report, error) {
	r := &Report{Blockers: []Item{}, Missing: []Item{}, Review: []Item{}, Checked: []Item{}}
	var controls *security.Report
	if len(inputs) > 0 {
		var err error
		controls, err = security.InspectRoot(ctx, root, inputs, limit)
		if err != nil {
			return nil, err
		}
	}
	covered := map[string]bool{}
	for i, run := range runs {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		saved, err := plan.ReadSaved(root, run.Plan, run.ID, run.Recording)
		if err != nil {
			r.Missing = append(r.Missing, Item{Run: i + 1, Area: "Saved run", Evidence: "The summary could not be verified against its plan.",
				Next: "Choose the matching local plan, run and any recording. Repeat the approved full plan if the evidence changed."})
			continue
		}
		r.includeRun(i+1, saved, covered)
	}
	for _, check := range []struct{ area, next string }{
		{"Build", "Save a full run with a required build that exits successfully."},
		{"Startup", "Verify the test app starts and answers the approved health check."},
		{"Valid example", "Check that an allowed example is accepted."},
		{"Invalid example", "Check that an unacceptable example is rejected."},
		{"Boundary example", "Check the exact limit agreed with the product owner."},
		{"Visible workflow", "Verify at least two visible checkpoints, including the final outcome of a critical journey."},
	} {
		if !covered[check.area] {
			r.Missing = append(r.Missing, Item{Area: check.area, Evidence: "No complete required check was verified.", Next: check.next})
		}
	}
	r.includeSecurity(controls)
	r.finish()
	return r, nil
}

// area uses safe labels derived from validated task types. For example, a
// single HTTP status can never supply the visible workflow comparison.
func area(row evidence.TaskResult) string {
	switch {
	case row.Rule != nil:
		switch row.Rule.Case {
		case "valid":
			return "Valid example"
		case "invalid":
			return "Invalid example"
		case "boundary":
			return "Boundary example"
		}
	case row.Workflow != nil && len(row.Workflow.Checkpoints) >= 2:
		return "Visible workflow"
	case row.Kind == "build":
		return "Build"
	case row.Kind == "start":
		return "Startup"
	case row.Browser != "":
		return "Browser visit"
	case row.Kind == "login":
		return "Sign-in"
	case row.Kind == "logout":
		return "Sign-out"
	case row.Kind == "api":
		return "API response"
	}
	return "Page status"
}

// includeRun keeps every failed assertion, even when another supplied run
// passed. A targeted retest cannot replace omitted checks from its full plan.
func (r *Report) includeRun(index int, saved evidence.Report, covered map[string]bool) {
	partial := len(saved.Results) != saved.TotalTasks
	if partial {
		r.Missing = append(r.Missing, Item{Run: index, Area: "Partial retest",
			Evidence: fmt.Sprintf("Only %d of %d planned checks were repeated.", len(saved.Results), saved.TotalTasks),
			Next:     "Repeat the full plan for this build. A targeted rerun cannot clear omitted checks."})
	}
	for i, row := range saved.Results {
		item := Item{Run: index, Task: i + 1, Area: area(row)}
		if !partial && row.Required && (row.Outcome == "PASS" || row.Outcome == "FAIL") {
			covered[item.Area] = true
		}
		switch {
		case row.Outcome == "PASS":
			switch {
			case row.Workflow != nil:
				item.Evidence = fmt.Sprintf("Confirmed %d of %d visible checkpoints.", row.Workflow.Matched, len(row.Workflow.Checkpoints))
			case row.Kind == "build":
				item.Evidence = "The approved build completed successfully."
			case row.Browser != "":
				item.Evidence = "The browser confirmed the expected result."
			default:
				item.Evidence = fmt.Sprintf("The app returned the expected HTTP %d response.", row.Actual)
			}
			if !row.Required {
				item.Evidence += " This check was optional."
			}
			r.Checked = append(r.Checked, item)
		case row.Required && row.Outcome == "FAIL":
			item.Evidence = "A required result differed from the approved expectation."
			if row.FailedStep > 0 {
				item.Evidence = fmt.Sprintf("A required result failed at step %d.", row.FailedStep)
			}
			if row.Workflow != nil {
				item.Evidence += fmt.Sprintf(" Confirmed %d of %d visible checkpoints.", row.Workflow.Matched, len(row.Workflow.Checkpoints))
			}
			item.Next = "Open the local result, fix the cause and rerun the complete plan with the same expectations."
			r.Blockers = append(r.Blockers, item)
		case row.Browser != "" && row.Outcome == "ERROR" && row.Code == "BROWSER_PROFILE_CLEANUP":
			item.Evidence = "BrewQA could not remove the temporary browser profile."
			item.Next = "Ask the test operator to verify cleanup on that computer, then repeat the check."
			r.Missing = append(r.Missing, item)
		case row.Required || row.Code == "CANCELLED" || row.Code == "RUN_TIMEOUT":
			item.Evidence = "The comparison did not finish."
			item.Next = "Check the local run for an unavailable service, blocked prerequisite or interruption, then repeat it."
			r.Missing = append(r.Missing, item)
		default:
			item.Evidence = "An optional check did not pass."
			item.Next = "Decide whether this affects the release and repeat the check after investigation."
			r.Review = append(r.Review, item)
		}
	}
}

// includeSecurity keeps possible credentials separate from high-severity
// audit or control findings. A pattern match needs private confirmation.
func (r *Report) includeSecurity(s *security.Report) {
	missing := []string{"source", "bundle", "manifest", "audit", "controls"}
	if s != nil {
		missing = s.Unchecked
		for _, c := range s.Checks {
			item := Item{File: c.File, Area: c.Area, Evidence: c.Evidence, Severity: c.Severity}
			if c.Fix != "" {
				item.Next = c.Fix + " " + c.Verify
			}
			switch {
			case c.Status == security.Checked:
				r.Checked = append(r.Checked, item)
			case c.Status == security.Incomplete:
				r.Missing = append(r.Missing, item)
			case (c.Area == "audit" || c.Area == "query" || c.Area == "authorization") && (c.Severity == "high" || c.Severity == "critical"):
				r.Blockers = append(r.Blockers, item)
			default:
				r.Review = append(r.Review, item)
			}
		}
	}
	next := map[string]string{
		"source":   "Select an approved source file with --source.",
		"bundle":   "Select an actual browser asset from this build with --bundle.",
		"manifest": "Name the package.json file with --manifest.",
		"audit":    "Provide an existing npm audit report for the build with --audit.",
		"controls": "Supply isolated query, access and rate-limit evidence with --controls and the expected --limit.",
	}
	for _, kind := range missing {
		r.Missing = append(r.Missing, Item{Area: kind, Evidence: "No evidence selected.", Next: next[kind]})
	}
}
