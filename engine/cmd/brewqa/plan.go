package main

// A plan is a checklist. Preview, execution and retest use different permissions even when they
// refer to the same file.

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// planCommand takes the reviewed file and options to the shared runner. A retest also needs the
// earlier run and at least one selected check.
func planCommand(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: args[0]}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(jsonMode, "json", *jsonMode, "print JSON")
	req := plan.Request{Version: version}
	var collectForms bool
	flags.StringVar(&req.Root, "root", "", "approved project directory")
	flags.StringVar(&req.File, "plan", "", "relative JSON plan path")
	if out.Command != "test" {
		flags.Func("recording", "local recording ID", func(id string) error {
			if id == "" || req.Recording != "" {
				return fmt.Errorf("one recording ID required")
			}
			req.Recording = id
			return nil
		})
	}
	if out.Command != "plan" {
		req.Permissions.Bind(flags, &req.Node)
		flags.StringVar(&req.Target, "target", "", "approved loopback origin")
		flags.StringVar(&req.Approved, "approve", "", "reviewed plan SHA-256")
		profile := "espresso"
		if out.Command == "replay" {
			profile = "americano"
		}
		flags.StringVar(&req.Profile, "profile", profile, "test profile")
		flags.StringVar(&req.Browser, "browser", "", "approve a fresh chrome, chromium or edge process")
		flags.BoolVar(&req.Save, "save", false, "save local evidence under .brewqa/runs")
		flags.BoolVar(&collectForms, "forms", false, "list fields on reviewed page audits")
		flags.BoolVar(&req.Suggest, "suggest", false, "list fields with safe example answers and questions for review")
	}
	if out.Command == "retest" {
		flags.StringVar(&req.RetestOf, "run", "", "previous saved run ID")
		flags.Func("only", "task ID to rerun, repeatable", func(id string) error {
			req.Only = append(req.Only, id)
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || req.Root == "" || req.File == "" ||
		(out.Command == "replay" && req.Recording == "") ||
		(out.Command == "retest" && (req.RetestOf == "" || len(req.Only) == 0)) {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	if out.Command == "plan" {
		if req.Recording != "" {
			replay, err := plan.ReviewReplay(req.Root, req.File, req.Recording)
			if err != nil {
				out.Error = err.Error()
			} else {
				out.Replay = &replay
			}
			return out
		}
		review, err := plan.Load(req.Root, req.File)
		if err != nil {
			out.Error = err.Error()
		} else {
			out.Review = &review
		}
		return out
	}
	if collectForms || req.Suggest {
		req.Forms = make(map[string]browser.FormInventory)
	}
	report, err := plan.Run(ctx, req)
	if err != nil {
		out.Error = err.Error()
	} else {
		out.Report = &report
		out.Forms = req.Forms
	}
	return out
}

// planText prints the agreed steps before execution or the observed results afterwards. A
// failed click can be traced to its step number.
func (o output) planText() string {
	var b strings.Builder
	if r := o.Review; r != nil {
		fmt.Fprintf(&b, "Preview only | %s | %s | %s\n", r.Plan.ID, r.Plan.Target, r.Plan.Profile)
		for _, t := range r.Plan.Tasks {
			if r.Plan.Suite() {
				if rule := browser.NewRule(t.RuleCase, t.Steps); rule != nil {
					fmt.Fprintf(&b, "%s | %s case | Expected %s\n", t.ID, rule.Case, rule.ExpectedLabel())
				}
				if len(t.Choices) > 0 {
					fmt.Fprintf(&b, "%s | Record one visit to %s. Start with %q.\n", t.ID, t.Path, *t.Steps[0].Value)
					b.WriteString("Choose actions by number in any order. Use each at most once within three minutes.\n")
					for i, choice := range t.Choices {
						fmt.Fprintf(&b, "  %d. %s (%s)\n", i+1, choice.Label, choice.Action)
					}
					fmt.Fprintf(&b, "Finish with %q. Stop if %q appears. Review the recording before replay.\n", *t.Steps[1].Value, t.ErrorTestID)
					b.WriteString("Check all sample values in the menu below before approving.\n")
				} else if workflow := browser.NewWorkflow(t.ErrorTestID, t.Steps); workflow != nil {
					fmt.Fprintf(&b, "%s | Check visible text at steps %v | Stop if %q appears\n", t.ID, workflow.Checkpoints, t.ErrorTestID)
				}
				if browser.Submits(t.Steps) {
					fmt.Fprintf(&b, "%s needs --allow-submit to rehearse the local submit event. No form request will be sent.\n", t.ID)
				}
				task, err := json.MarshalIndent(t, "", "  ")
				if err != nil {
					return "PLAN_INVALID"
				}
				fmt.Fprintf(&b, "%s\n", task)
				continue
			}
			fmt.Fprintf(&b, "%s  GET %s  expect %d  %d ms  required=%t  dependsOn=%v\n", t.ID, t.Path, t.Expect.Status, t.TimeoutMS, *t.Required, t.DependsOn)
			for _, asset := range t.Assets {
				fmt.Fprintf(&b, "  Asset GET %s\n", asset)
			}
			for i, step := range t.Steps {
				fmt.Fprintf(&b, "  %d. %s [data-testid=%q]", i+1, step.Action, step.TestID)
				if step.Value != nil {
					fmt.Fprintf(&b, " %q", *step.Value)
				}
				b.WriteByte('\n')
			}
		}
		fmt.Fprintf(&b, "Order: %s\nSHA-256: %s", strings.Join(r.Order, " -> "), r.Hash)
		return b.String()
	}
	r := o.Report
	fmt.Fprintf(&b, "%s | %s\nSHA-256: %s", r.Verdict, r.PlanID, r.Hash)
	if r.RetestOf != "" {
		fmt.Fprintf(&b, "\nRetest of %s | %d of %d checks including prerequisites", r.RetestOf, len(r.Results), r.TotalTasks)
	}
	if r.RunID != "" {
		fmt.Fprintf(&b, "\nRun ID: %s\nReport: .brewqa/runs/%s/report.html", r.RunID, r.RunID)
	}
	for _, t := range r.Results {
		if t.Kind == "build" {
			fmt.Fprintf(&b, "\n%s  %s  expected exit 0", t.Outcome, t.ID)
			if t.ExitCode != nil {
				fmt.Fprintf(&b, ", received exit %d", *t.ExitCode)
			}
		} else {
			fmt.Fprintf(&b, "\n%s  %s  expected %d", t.Outcome, t.ID, t.Expected)
		}
		if t.Actual != 0 {
			fmt.Fprintf(&b, ", received %d", t.Actual)
		}
		if t.Browser != "" {
			fmt.Fprintf(&b, "  %s  %d steps", t.Browser, t.Steps)
			if t.FailedStep != 0 {
				fmt.Fprintf(&b, "  failed step %d", t.FailedStep)
			}
		}
		if t.Audit {
			b.WriteString("  page checks")
		}
		if t.Capture && t.Visual == nil {
			b.WriteString("  screenshot unavailable")
		}
		for _, issue := range t.Issues {
			fmt.Fprintf(&b, "  %s x%d", issue.Code, issue.Count)
		}
		if v := t.Visual; v != nil {
			fmt.Fprintf(&b, "  shot-%s.png", v.SHA256)
			if v.ChangedPixels != nil {
				fmt.Fprintf(&b, "  %d changed pixels (limit %d)", *v.ChangedPixels, *v.MaxChangedPixels)
			}
			if v.DiffSHA256 != "" {
				fmt.Fprintf(&b, "  diff-%s.png", v.DiffSHA256)
			}
		}
		fmt.Fprintf(&b, "  %d ms", t.DurationMS)
		if t.Code != "" {
			fmt.Fprintf(&b, "  %s", t.Code)
			switch t.Code {
			case "REPLAY_TARGET_CHANGED":
				b.WriteString("\n  The recorded control changed. Check its purpose. Retest after restoring it, or record and review a new visit if the change was intentional.")
			case "SCREEN_ERROR":
				b.WriteString("\n  The page opened, but the app showed the error marked in the plan.")
			case "SCREEN_UNSETTLED":
				b.WriteString("\n  The page stayed busy or the expected text did not stay visible long enough.")
			case "FORM_INVALID":
				b.WriteString("\n  The browser flagged a missing or invalid answer. The submit rehearsal stopped.")
			case "VALIDITY_MISMATCH":
				b.WriteString("\n  The page opened. The field did not show the expected validation result.")
			case "REQUIRED_MISMATCH":
				b.WriteString("\n  The page opened. The required marker differed from the plan.")
			case "ELEMENT_VISIBLE":
				b.WriteString("\n  The page opened. The control was still visible when it should have been hidden.")
			}
		}
		if t.Rule != nil {
			fmt.Fprintf(&b, "\n  %s case | Expected %s | Observed %s", t.Rule.Case, t.Rule.ExpectedLabel(), t.Rule.ObservedLabel())
		}
		if w := t.Workflow; w != nil {
			fmt.Fprintf(&b, "\n  Visible results confirmed %d of %d | Planned steps %v", w.Matched, len(w.Checkpoints), w.Checkpoints)
		}
		if fields, ok := o.Forms[t.ID]; ok {
			describeFields(&b, fields)
		}
	}
	return b.String()
}

// describeFields lists anonymous changes and the last inspected screen. A field that
// appears after Next keeps its number if Back hides it and Next reveals it again.
func describeFields(b *strings.Builder, inventory browser.FormInventory) {
	shown := make(map[int]browser.Suggestion)
	firstExample := true
	// Show advice beside the first appearance of a field, even if the last screen is
	// an empty confirmation. Repeat it only when the advice or page actually changes.
	advice := func(f browser.Field) {
		s := f.Suggestion
		if s == nil || f.ID > 0 && shown[f.ID] == *s {
			return
		}
		if firstExample {
			b.WriteString("\n      Examples only. Review any answers before adding them to a separate approved check.")
			firstExample = false
		}
		b.WriteString("\n      ")
		if s.Value != "" {
			fmt.Fprintf(b, "Try %q. ", s.Value)
		}
		b.WriteString(s.Reason)
		if s.Question != "" {
			fmt.Fprintf(b, " %s", s.Question)
		}
		shown[f.ID] = *s
	}
	for _, change := range inventory.Changes {
		if change.Step == 0 {
			b.WriteString("\n  Opening screen")
		} else {
			fmt.Fprintf(b, "\n  Step %d (%s)", change.Step, change.Action)
		}
		fmt.Fprintf(b, " %d visible, %d hidden or inactive.", change.Visible, change.Hidden)
		if change.NewPage {
			b.WriteString(" New page. Field numbers start over.")
			clear(shown)
		}
		if change.Partial {
			fmt.Fprintf(b, " Comparison incomplete. %d omitted on this screen.", change.Omitted)
		}
		for _, field := range change.Added {
			fmt.Fprintf(b, "\n    In view #%d %s", field.ID, field.Kind)
			if field.Required {
				b.WriteString(", required")
			}
			if field.Invalid {
				b.WriteString(", needs an answer or correction")
			}
			advice(field)
		}
		for _, id := range change.Removed {
			fmt.Fprintf(b, "\n    Left view #%d", id)
		}
		for _, field := range change.Changed {
			fmt.Fprintf(b, "\n    Changed #%d %s", field.ID, field.Kind)
			if field.Required {
				b.WriteString(", required")
			} else {
				b.WriteString(", no required marker")
			}
			switch {
			case field.Disabled:
				b.WriteString(", disabled")
			case field.ReadOnly:
				b.WriteString(", read only")
			case field.Invalid:
				b.WriteString(", needs an answer or correction")
			default:
				b.WriteString(", no error flagged")
			}
			advice(field)
		}
	}
	fmt.Fprintf(b, "\n  %d visible fields listed, %d hidden or inactive, %d omitted.", len(inventory.Fields), inventory.Hidden, inventory.Omitted)
	if len(inventory.Changes) > 0 {
		b.WriteString(" Last inspected screen.")
	} else {
		b.WriteString(" Current screen only.")
	}
	if inventory.Omitted > 0 {
		b.WriteString("\n  Incomplete inventory. Review the additional controls separately.")
	}
	for i, f := range inventory.Fields {
		group := "Standalone"
		if f.Form != 0 {
			group = fmt.Sprintf("Form %d", f.Form)
		}
		kind := f.Kind
		switch kind {
		case "textarea":
			kind = "multi-line text"
		case "select":
			kind = "selection list"
		case "tel":
			kind = "phone number"
		case "url":
			kind = "web address"
		}
		fmt.Fprintf(b, "\n    %s, field %d, %s", group, i+1, kind)
		if f.ID > 0 {
			fmt.Fprintf(b, " (#%d)", f.ID)
		}
		if f.InputMode != "" && f.InputMode != f.Kind {
			fmt.Fprintf(b, ", %s keyboard", f.InputMode)
		}
		for _, hint := range []struct {
			show bool
			text string
		}{
			{f.Required, "required"}, {f.Disabled, "disabled"}, {f.ReadOnly, "read only"},
			{f.Invalid, "needs an answer or correction"},
			{f.Multiple, "allows multiple choices"}, {f.Constrained, "has input rules"},
			{!f.Labeled, "check the missing label"}, {f.Sensitive, "use test data only"},
			{f.Kind == "custom", "review this control manually"},
		} {
			if hint.show {
				fmt.Fprintf(b, ", %s", hint.text)
			}
		}
		advice(f)
	}
}
