package main

import (
	"context"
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
	profile := "espresso"
	if out.Command != "plan" {
		flags.StringVar(&req.Target, "target", "", "approved loopback origin")
		flags.StringVar(&req.Approved, "approve", "", "reviewed plan SHA-256")
		flags.StringVar(&profile, "profile", "espresso", "test profile")
		flags.BoolVar(&req.Save, "save", false, "save local evidence under .brewqa/runs")
	}
	if out.Command == "retest" {
		flags.StringVar(&req.RetestOf, "run", "", "previous saved run ID")
		flags.Func("only", "task ID to rerun, repeatable", func(id string) error {
			req.Only = append(req.Only, id)
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || req.Root == "" || req.File == "" || profile != "espresso" ||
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
		fmt.Fprintf(&b, "Preview only | %s | %s\n", r.Plan.ID, r.Plan.Target)
		for _, t := range r.Plan.Tasks {
			fmt.Fprintf(&b, "%s  GET %s  expect %d  %d ms  required=%t  dependsOn=%v\n", t.ID, t.Path, t.Expect.Status, t.TimeoutMS, *t.Required, t.DependsOn)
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
		fmt.Fprintf(&b, "\n%s  %s  expected %d", t.Outcome, t.ID, t.Expected)
		if t.Actual != 0 {
			fmt.Fprintf(&b, ", received %d", t.Actual)
		}
		fmt.Fprintf(&b, "  %d ms", t.DurationMS)
		if t.Code != "" {
			fmt.Fprintf(&b, "  %s", t.Code)
		}
	}
	return b.String()
}
