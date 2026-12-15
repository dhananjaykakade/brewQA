package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

func planCommand(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: args[0]}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(jsonMode, "json", *jsonMode, "print JSON")
	req := plan.Request{Version: version}
	flags.StringVar(&req.Root, "root", "", "approved project directory")
	flags.StringVar(&req.File, "plan", "", "relative JSON plan path")
	if out.Command != "plan" {
		req.Permissions.Bind(flags, &req.Node)
		flags.StringVar(&req.Target, "target", "", "approved loopback origin")
		flags.StringVar(&req.Approved, "approve", "", "reviewed plan SHA-256")
		flags.StringVar(&req.Profile, "profile", "espresso", "test profile")
		flags.StringVar(&req.Browser, "browser", "", "approve a fresh chrome, chromium or edge process")
		flags.BoolVar(&req.Save, "save", false, "save local evidence under .brewqa/runs")
	}
	if out.Command == "retest" {
		flags.StringVar(&req.RetestOf, "run", "", "previous saved run ID")
		flags.Func("only", "task ID to rerun, repeatable", func(id string) error {
			req.Only = append(req.Only, id)
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || req.Root == "" || req.File == "" ||
		(out.Command == "retest" && (req.RetestOf == "" || len(req.Only) == 0)) {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	if out.Command == "plan" {
		review, err := plan.Load(req.Root, req.File)
		if err != nil {
			out.Error = err.Error()
		} else {
			out.Review = &review
		}
		return out
	}
	report, err := plan.Run(ctx, req)
	if err != nil {
		out.Error = err.Error()
	} else {
		out.Report = &report
	}
	return out
}

func (o output) planText() string {
	var b strings.Builder
	if r := o.Review; r != nil {
		fmt.Fprintf(&b, "Preview only | %s | %s | %s\n", r.Plan.ID, r.Plan.Target, r.Plan.Profile)
		for _, t := range r.Plan.Tasks {
			if r.Plan.SchemaVersion == "1.3" || r.Plan.SchemaVersion == "1.4" {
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
		}
	}
	return b.String()
}
