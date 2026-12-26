package main

// Start here for commands typed into a terminal. For example, brewqa discover lists potential
// pages, while brewqa test runs the checks the operator approved.

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/buildinfo"
	"github.com/dhananjaykakade/brewQA/engine/internal/discovery"
	"github.com/dhananjaykakade/brewQA/engine/internal/doctor"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/mcp"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
	"github.com/dhananjaykakade/brewQA/engine/internal/readiness"
	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

const (
	// version uses the same release number as the packaged command.
	version = buildinfo.Version
	// inspectionTimeout limits a project inspection to ten seconds.
	inspectionTimeout = 10 * time.Second
	// usage lists commands and the choices a user must supply for each.
	usage = `BrewQA — local web project checks

  brewqa doctor [--root DIR] [--json]
  brewqa discover [--root DIR] [--json]
  brewqa security --root DIR [--source FILE] [--bundle FILE] [--manifest package.json]
      [--audit REPORT.json] [--controls OBSERVATIONS.json --limit N [--access owner|admin]] [--json]
  brewqa readiness --root DIR [--plan FILE.json [--recording ID] --run ID]... [security file flags] [--json]
  brewqa espresso --target http://127.0.0.1:PORT [--path /] [--expect 200] [--json]
  brewqa draft --root DIR --target ORIGIN [--package DIR] [--path PAGE...] [--audit] [--capture] [--json]
  brewqa plan --root DIR --plan FILE.json [--recording ID] [--json]
  brewqa connect --root DIR --plan FILE.json --target ORIGIN [--browser NAME] [--run ID --only TASK...]
  brewqa record --root DIR --plan MENU.json --target ORIGIN --browser NAME --approve MENU_SHA256 --save [--json]
  brewqa replay --root DIR --plan MENU.json --recording ID --target ORIGIN --browser NAME --approve REPLAY_SHA256 [--save] [--json]
  brewqa test --root DIR --plan FILE.json --target ORIGIN --approve SHA256 [--save] [--json]
  brewqa retest --root DIR --plan FILE.json --target ORIGIN --approve SHA256 --run ID --only TASK [--only TASK...] [--recording ID] [--save] [--json]
  brewqa mcp --root DIR [--target ORIGIN --approve SHA256 [--browser NAME] [--allow-save]]
  brewqa --version

Doctor and discover never start your app. Espresso makes one GET to an authorized
local test server. Use an explicit port and a literal path. Redirects stop the check.
Security reads 1 to 16 named local files offline. Repeat file flags except --controls.
Supply the expected request allowance with --limit (1 to 100) for rate evidence.
Access defaults to an owner-only read. Use --access admin for an administrator-only check.
Readiness compares up to eight saved runs with their original plans, offline.
Use --root alone for the checklist. A release always needs human confirmation.
Plan previews the checks without contacting the app. Test requires the reviewed
hash and exact loopback origin. Never approve a plan without reviewing it.
Connect prints a private review link for an already running local test app.
To repeat a saved check, add --run RUN_ID --only TASK. Review its prerequisites too.
Open it on this computer within five minutes. Choose Cancel or press Ctrl+C to stop.
For browser checks add --browser chrome, chromium or edge. Use test for app commands and APIs.
For browser plans add --profile americano --browser chrome (or chromium or edge)
to test or retest. This permits a temporary profile and the reviewed interactions.
For app plans add --profile americano and explicitly approve the required actions
  --allow-build --allow-start --allow-auth --allow-write
Build and startup also require --node ABSOLUTE_PATH. MCP accepts the same action grants.
Retest runs selected checks and their prerequisites with the original assertions.
Screenshots require the reviewed visual task, --allow-screenshots and --save.
Add --forms to test or retest for a field inventory on approved page audits.
Use --suggest to include invented examples and questions. It adds no typing.
On audited visits (1.5 through 1.7), --forms also shows how fields change. A submit step
requires --allow-submit to rehearse a local event. No form request is sent.
Rule plans (1.6) label valid, invalid and boundary examples. Each result compares
the approved expectation with the observed field error, text match or value match.
Workflow plans (1.7) start and end with expectText. A visible errorTestId stops
the visit even if the page returned 200. Results count confirmed text checks.
Recording menus (1.8) allow up to ten different choices in one browser visit.
Use numbers only, 0 to finish or q to discard. The session lasts three minutes.
Record needs --save for .brewqa/recordings. Review with plan --recording ID.
Only replay accepts the new fingerprint for the first run of that sequence.
Use --save to write a new local record under .brewqa/runs/ in the approved root.
Exit codes: 0 completed, 1 required assertion failed, 2 incomplete or invalid, 3 review.`
)

// output holds one answer. A discovery request includes candidate pages, while a completed test
// includes a report and may include a separate field inventory.
type output struct {
	Version      string                           `json:"version"`
	Command      string                           `json:"command"`
	Error        string                           `json:"error,omitempty"`
	Capabilities *doctor.Capabilities             `json:"capabilities,omitempty"`
	Project      *discovery.Project               `json:"project,omitempty"`
	Security     *security.Report                 `json:"security,omitempty"`
	Readiness    *readiness.Report                `json:"readiness,omitempty"`
	Result       *httpcheck.Result                `json:"result,omitempty"`
	Review       *plan.Review                     `json:"review,omitempty"`
	RecordingID  string                           `json:"recordingId,omitempty"`
	Replay       *plan.ReplayReview               `json:"replay,omitempty"`
	Report       *evidence.Report                 `json:"report,omitempty"`
	Forms        map[string]browser.FormInventory `json:"forms,omitempty"`
}

// main starts the command and listens for a request to stop. Pressing Ctrl+C gives running work
// a chance to close its resources.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run routes the request and chooses the exit code used by other tools. A failed required check
// returns 1, while an unfinished check returns 2.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" ||
		(len(args) == 2 && (args[1] == "--help" || args[1] == "-h")) {
		return emit(stdout, usage, 0)
	}
	if len(args) == 1 && args[0] == "--version" {
		return emit(stdout, "brewqa "+version, 0)
	}
	if args[0] == "mcp" {
		input, err := mcpInput()
		if err != nil {
			return emit(stderr, "BrewQA MCP: INPUT_UNAVAILABLE", 2)
		}
		err = mcp.Serve(ctx, args[1:], version, input, stdout)
		if input != os.Stdin {
			// Serve also closes the input on cancellation.
			if closeErr := input.Close(); closeErr != nil && !errors.Is(closeErr, os.ErrClosed) && err == nil {
				err = errors.New("INPUT_CLOSE_ERROR")
			}
		}
		if err != nil {
			return emit(stderr, "BrewQA MCP: "+err.Error(), 2)
		}
		return 0
	}
	jsonMode := slices.Contains(args, "--json") || slices.Contains(args, "--json=true")
	var result output
	if args[0] == "connect" {
		result = connectCommand(ctx, args[1:], stderr)
	} else if args[0] == "record" {
		result = recordCommand(ctx, args, &jsonMode, os.Stdin, stderr)
	} else {
		result = execute(ctx, args, &jsonMode)
	}
	code := 0
	if result.Error != "" {
		code = 2
	}
	if result.Security != nil {
		switch result.Security.Verdict {
		case security.Checked:
			code = 0
		case security.Review:
			code = 3
		default:
			code = 2
		}
	}
	if result.Report != nil {
		code = verdictCode(result.Report.Verdict)
	} else if result.Readiness != nil {
		code = verdictCode(result.Readiness.Verdict)
	}
	if result.Result != nil {
		switch result.Result.Outcome {
		case "PASS":
			code = 0
		case "FAIL":
			code = 1
		default:
			code = 2
		}
	}
	if jsonMode {
		data, err := json.Marshal(result)
		if err != nil {
			return emit(stderr, "OUTPUT_ERROR", 2)
		}
		return emit(stdout, string(data), code)
	}
	if result.Error != "" {
		if result.Command == "connect" {
			return emit(stderr, "BrewQA: "+result.Error+"\n"+connectHint(result.Error), code)
		}
		if hint := recordingHint(result.Command, result.Error); hint != "" {
			return emit(stderr, "BrewQA: "+result.Error+"\n"+hint, code)
		}
		return emit(stderr, "BrewQA: "+result.Error+" (see brewqa --help)", code)
	}
	return emit(stdout, result.text(), code)
}

// verdictCode keeps test and release decisions consistent. For example,
// a required failure returns 1 even when other evidence is missing.
func verdictCode(verdict string) int {
	switch verdict {
	case plan.Passed:
		return 0
	case plan.NotReady:
		return 1
	case plan.ReviewNeeded:
		return 3
	default:
		return 2
	}
}

// emit writes one reply and preserves the result code. If the destination cannot receive it,
// the command reports an incomplete result.
func emit(w io.Writer, s string, code int) int {
	if _, err := fmt.Fprintln(w, s); err != nil {
		return 2
	}
	return code
}

// execute checks which options apply to the requested operation. For example, espresso accepts
// a local address and an expected status while discover opens a folder.
func execute(ctx context.Context, args []string, jsonMode *bool) output {
	out := output{Version: version, Command: "unknown"}
	command := args[0]
	if command == "security" || command == "readiness" {
		return reviewCommand(ctx, args, jsonMode)
	}
	if command == "draft" {
		return draftCommand(ctx, args, jsonMode)
	}
	if command == "plan" || command == "test" || command == "retest" || command == "replay" {
		return planCommand(ctx, args, jsonMode)
	}
	if command != "doctor" && command != "discover" && command != "espresso" {
		out.Error = "UNKNOWN_COMMAND"
		return out
	}
	out.Command = command
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard) // An invalid argument can contain private input.
	flags.BoolVar(jsonMode, "json", *jsonMode, "print JSON")
	var rootDir, target, route string
	var status int
	if command == "espresso" {
		flags.StringVar(&target, "target", "", "approved loopback origin")
		flags.StringVar(&route, "path", "/", "literal request path")
		flags.IntVar(&status, "expect", 200, "expected status")
	} else {
		flags.StringVar(&rootDir, "root", ".", "project directory")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	if command == "espresso" {
		result := httpcheck.Run(ctx, target, route, status)
		out.Result = &result
		return out
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		out.Error = "ROOT_UNAVAILABLE"
		return out
	}
	if command == "doctor" {
		checks := doctor.Check()
		out.Capabilities = &checks
	} else {
		limited, cancel := context.WithTimeout(ctx, inspectionTimeout)
		defer cancel()
		project, err := discovery.Inspect(limited, root)
		if err != nil {
			if limited.Err() != nil {
				out.Error = "INSPECTION_INTERRUPTED"
			} else {
				out.Error = err.Error()
			}
		} else {
			out.Project = &project
		}
	}
	if err := root.Close(); err != nil && out.Error == "" {
		out.Error = "ROOT_CLOSE_ERROR"
	}
	return out
}

// text turns the answer into a readable summary. A failed status check can show expected 200
// and received 404 without displaying the page body.
func (o output) text() string {
	if o.RecordingID != "" {
		return "Final check passed. Recording saved locally.\nRecording ID: " + o.RecordingID + "\nReview with plan --recording " + o.RecordingID + " and the same --root and --plan before replay."
	}
	if o.Replay != nil {
		return replayText(o.Replay)
	}
	if o.Command == "draft" && o.Review != nil {
		data, err := json.MarshalIndent(o.Review.Plan, "", "  ")
		if err != nil {
			return "PLAN_INVALID"
		}
		return string(data)
	}
	if o.Review != nil || o.Report != nil {
		return o.planText()
	}
	if o.Security != nil {
		return o.Security.Text()
	}
	if o.Readiness != nil {
		return o.Readiness.Text()
	}
	if c := o.Capabilities; c != nil {
		browser := c.Browser
		if browser == "" {
			browser = "not found"
		}
		text := fmt.Sprintf("BrewQA %s | %s/%s\nProject directory opened\nNode: %t  npm: %t  pnpm: %t  Git: %t\nBrowser executable: %s (not launched)", version, c.OS, c.Arch, c.Node, c.NPM, c.PNPM, c.Git, browser)
		if len(c.Warnings) > 0 {
			text += "\nWarnings: " + strings.Join(c.Warnings, ", ")
		}
		return text
	}
	if p := o.Project; p != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "Framework: %s\nScripts: %s\nCandidate routes (untested): %d", p.Framework, strings.Join(p.Scripts, ", "), len(p.Routes))
		for _, route := range p.Routes {
			fmt.Fprintf(&b, "\n  %s %s", route.Kind, route.Path)
		}
		for _, child := range p.Packages {
			fmt.Fprintf(&b, "\nPackage %s | %s\nScripts: %s", child.Directory, child.Framework, strings.Join(child.Scripts, ", "))
			for _, route := range child.Routes {
				fmt.Fprintf(&b, "\n  %s %s", route.Kind, route.Path)
			}
			if len(child.Gaps) > 0 {
				fmt.Fprintf(&b, "\n  Limits: %s", strings.Join(child.Gaps, ", "))
			}
		}
		if len(p.Gaps) > 0 {
			fmt.Fprintf(&b, "\nCoverage limits: %s", strings.Join(p.Gaps, ", "))
		}
		return b.String()
	}
	r := o.Result
	actual := "no response"
	if r.Actual != 0 {
		actual = fmt.Sprint(r.Actual)
	}
	return strings.TrimSpace(fmt.Sprintf("%s  GET expected %d, received %s (%d ms)  %s", r.Outcome, r.Expected, actual, r.DurationMS, r.Code))
}
