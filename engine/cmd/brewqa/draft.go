package main

// Drafting gives a reviewer something concrete to inspect before any network request.

import (
	"context"
	"flag"
	"io"
	"os"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// draftCommand turns selected project pages into a proposal. For example, a request for the
// menu can include a page audit without opening the menu or creating a report.
func draftCommand(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: "draft"}
	flags := flag.NewFlagSet("draft", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var opts plan.DraftOptions
	dir := flags.String("root", "", "approved workspace")
	flags.StringVar(&opts.Target, "target", "", "proposed local test origin")
	flags.StringVar(&opts.Package, "package", "", "exact discovered package directory")
	flags.BoolVar(&opts.Audit, "audit", false, "propose page diagnostics")
	flags.BoolVar(&opts.Capture, "capture", false, "propose a local screenshot")
	flags.BoolVar(jsonMode, "json", *jsonMode, "include review metadata")
	flags.Func("path", "static page to include, repeatable", func(path string) error {
		opts.Checks = append(opts.Checks, plan.Proposal{Path: path, Status: 200})
		return nil
	})
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *dir == "" || opts.Target == "" {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	root, err := os.OpenRoot(*dir)
	if err != nil {
		out.Error = "ROOT_UNAVAILABLE"
		return out
	}
	limited, cancel := context.WithTimeout(ctx, inspectionTimeout)
	defer cancel()
	review, err := plan.Draft(limited, root, opts)
	if closeErr := root.Close(); closeErr != nil {
		out.Error = "ROOT_CLOSE_ERROR"
	} else if err != nil {
		out.Error = err.Error()
	} else {
		out.Review = &review
	}
	return out
}
