package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"strconv"

	"github.com/dhananjaykakade/brewQA/engine/internal/readiness"
	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// reviewCommand preserves the order of explicit file flags. For example,
// --bundle site.js --source app.ts makes the source file number two. No
// implicit folder, package manager or running application is involved.
func reviewCommand(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: args[0]}
	flags := flag.NewFlagSet(out.Command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(jsonMode, "json", *jsonMode, "print JSON")
	var dir string
	var inputs []security.Input
	var expected security.Expectations
	flags.Func("root", "approved project directory", func(value string) error {
		if dir != "" || value == "" {
			return errors.New("invalid root")
		}
		dir = value
		return nil
	})
	for _, kind := range security.InputKinds() {
		flags.Func(kind, "approved file below root", func(name string) error {
			inputs = append(inputs, security.Input{Kind: kind, Path: name})
			return nil
		})
	}
	flags.Func("limit", "expected request allowance", func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil || expected.Limit != 0 || n < 1 || n > 100 {
			return errors.New("invalid allowance")
		}
		expected.Limit = n
		return nil
	})
	flags.Func("access", "expected access policy", func(value string) error {
		if expected.Access != "" || (value != "owner" && value != "admin") {
			return errors.New("invalid access policy")
		}
		expected.Access = value
		return nil
	})
	var runs []readiness.Run
	var pending readiness.Run
	if out.Command == "readiness" {
		flags.Func("plan", "original plan for the next saved run", func(file string) error {
			if file == "" || pending.Plan != "" || len(runs) >= readiness.MaxRuns {
				return errors.New("invalid plan selection")
			}
			pending.Plan = file
			return nil
		})
		flags.Func("recording", "recording for this replay", func(id string) error {
			if id == "" || pending.Plan == "" || pending.Recording != "" {
				return errors.New("invalid recording selection")
			}
			pending.Recording = id
			return nil
		})
		flags.Func("run", "saved result for the preceding plan", func(id string) error {
			if id == "" || pending.Plan == "" {
				return errors.New("invalid run selection")
			}
			pending.ID = id
			runs = append(runs, pending)
			pending = readiness.Run{}
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || pending.Plan != "" {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	limited, cancel := context.WithTimeout(ctx, inspectionTimeout)
	defer cancel()
	var err error
	if out.Command == "readiness" {
		out.Readiness, err = readiness.Inspect(limited, dir, runs, inputs, expected)
	} else {
		out.Security, err = security.Inspect(limited, dir, inputs, expected)
	}
	if err != nil {
		out.Error = err.Error()
	}
	return out
}
