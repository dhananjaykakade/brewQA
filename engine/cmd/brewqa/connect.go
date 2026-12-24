package main

// A local operator chooses the folder and address. For example, the dashboard
// can explain the invoice exercise, but only this command opens its plan.

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dhananjaykakade/brewQA/engine/internal/connection"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// readableChoice rejects invisible characters that can misrepresent a name
// during review, for example a line break or a direction override in a folder.
func readableChoice(value string) bool {
	return value != "" && utf8.ValidString(value) &&
		strings.IndexFunc(value, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

// connectCommand pins one directory through both review and execution. An edited
// expectation, e.g. 404 instead of 200, fails the runner's fresh approval check.
// See https://pkg.go.dev/os#OpenRoot and ../../internal/plan/run.go.
func connectCommand(ctx context.Context, args []string, terminal io.Writer) (out output) {
	out = output{Command: "connect", Version: version}
	req := plan.Request{Version: version}
	flags := flag.NewFlagSet("connect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	for name, dst := range map[string]*string{
		"root": &req.Root, "plan": &req.File, "target": &req.Target, "browser": &req.Browser, "run": &req.RetestOf,
	} {
		flags.Func(name, "one explicit choice", func(value string) error {
			if *dst != "" || !readableChoice(value) {
				return fmt.Errorf("missing, repeated or unreadable choice")
			}
			*dst = value
			return nil
		})
	}
	// For example, --only cart selects one result. The saved plan supplies
	// prerequisites. Neither the web page nor the report can add a command.
	flags.Func("only", "check to repeat, repeatable", func(id string) error {
		if !readableChoice(id) {
			return fmt.Errorf("missing check name")
		}
		req.Only = append(req.Only, id)
		return nil
	})
	if flags.Parse(args) != nil || flags.NArg() != 0 || req.Root == "" || req.File == "" || req.Target == "" ||
		(req.RetestOf == "") != (len(req.Only) == 0) {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	absolute, err := filepath.Abs(req.Root)
	if err != nil {
		out.Error = "ROOT_UNAVAILABLE"
		return out
	}
	req.Root, err = filepath.EvalSymlinks(absolute)
	if err != nil || !readableChoice(req.Root) {
		out.Error = "ROOT_UNAVAILABLE"
		return out
	}
	root, err := os.OpenRoot(req.Root)
	if err != nil {
		out.Error = "ROOT_UNAVAILABLE"
		return out
	}
	defer func() {
		if err := root.Close(); err != nil && out.Error == "" {
			out.Error = "ROOT_CLOSE_ERROR"
		}
	}()
	review, err := plan.LoadRoot(root, req.File)
	if err == nil && req.RetestOf != "" {
		review.Order, err = review.RetestOrder(root, req)
	}
	if err != nil {
		out.Error = err.Error()
		return out
	}
	approved, err := connection.Review(ctx, terminal, req, review)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	if ctx.Err() != nil {
		out.Error = "CONNECTION_CANCELLED"
		return out
	}
	report, err := plan.RunRoot(ctx, root, approved, nil)
	if err != nil {
		out.Error = err.Error()
	} else {
		out.Report = &report
	}
	return out
}

// connectHint explains the next step without copying private choices to the
// terminal. For example, a changed plan needs a new review, never a retry link.
func connectHint(code string) string {
	switch code {
	case "CONNECTION_CANCELLED", "CONNECTION_EXPIRED":
		return "No test started. No report was saved. Run connect again for a new link."
	case "APPROVAL_MISMATCH":
		return "The plan or address changed. Check the local address and review the plan again."
	case "RUN_PLAN_MISMATCH":
		return "This run used a different plan. Use the original plan or start a new full check."
	case "RUN_UNREADABLE":
		return "Check the folder, saved run ID and original browser. Keep the saved summary unchanged."
	case "INVALID_RETEST_SELECTION":
		return "Choose each check once from the saved run. For other checks, start a new full run."
	case "CONNECTION_SCOPE_DENIED":
		return "Choose page or browser checks for an already running app. Use the separate test or record guide for other plans."
	case "PROFILE_SCOPE_MISMATCH":
		return "Add --browser chrome, chromium or edge for browser checks only."
	case "INVALID_ARGUMENTS":
		return "Supply --root, --plan and --target once. For a retest, add --run and at least one --only."
	case "CONNECTION_UNAVAILABLE":
		return "Could not finish the private review on this computer. No test started."
	default:
		return "Check the project folder, local address and relative plan file with brewqa plan."
	}
}
