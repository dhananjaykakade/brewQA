package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"strconv"

	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// securityCommand preserves the order of explicit file flags. For example,
// --bundle site.js --source app.ts makes the source file number two. No
// implicit folder, package manager or running application is involved.
func securityCommand(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: "security"}
	flags := flag.NewFlagSet("security", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(jsonMode, "json", *jsonMode, "print JSON")
	var dir string
	var inputs []security.Input
	var limit int
	flags.Func("root", "approved project directory", func(value string) error {
		if dir != "" || value == "" {
			return errors.New("invalid root")
		}
		dir = value
		return nil
	})
	for _, kind := range []string{"source", "bundle", "manifest", "audit", "controls"} {
		flags.Func(kind, "approved file below root", func(name string) error {
			inputs = append(inputs, security.Input{Kind: kind, Path: name})
			return nil
		})
	}
	flags.Func("limit", "expected request allowance", func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil || limit != 0 || n < 1 || n > 100 {
			return errors.New("invalid allowance")
		}
		limit = n
		return nil
	})
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	limited, cancel := context.WithTimeout(ctx, inspectionTimeout)
	defer cancel()
	report, err := security.Inspect(limited, dir, inputs, limit)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.Security = report
	return out
}
