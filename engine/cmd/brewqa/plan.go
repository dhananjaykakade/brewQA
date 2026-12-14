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
	dir := flags.String("root", "", "approved project directory")
	file := flags.String("plan", "", "relative JSON plan path")
	var target, hash string
	profile := "espresso"
	if out.Command == "test" {
		flags.StringVar(&target, "target", "", "approved loopback origin")
		flags.StringVar(&hash, "approve", "", "reviewed plan SHA-256")
		flags.StringVar(&profile, "profile", "espresso", "test profile")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || *dir == "" || *file == "" || profile != "espresso" {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	if out.Command == "plan" {
		review, err := plan.Load(*dir, *file)
		if err != nil {
			out.Error = err.Error()
		} else {
			out.Review = &review
		}
		return out
	}
	report, err := plan.Run(ctx, *dir, *file, target, hash)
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
