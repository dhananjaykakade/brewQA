package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// recordCommand takes the operator's menu approval and explicit save permission.
// For example, a tester can enter 2, then 1, then 0 on separate lines.
func recordCommand(ctx context.Context, args []string, jsonMode *bool, input io.Reader, prompt io.Writer) output {
	out := output{Version: version, Command: "record"}
	fs := flag.NewFlagSet("record", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	req := plan.Request{Profile: "americano"}
	fs.StringVar(&req.Root, "root", "", "approved project directory")
	fs.StringVar(&req.File, "plan", "", "relative menu file")
	fs.StringVar(&req.Target, "target", "", "approved loopback origin")
	fs.StringVar(&req.Browser, "browser", "", "fresh browser to operate")
	fs.StringVar(&req.Profile, "profile", "americano", "record only a browser menu")
	fs.StringVar(&req.Approved, "approve", "", "reviewed menu SHA-256")
	fs.BoolVar(&req.Save, "save", false, "save a completed recording locally")
	fs.BoolVar(jsonMode, "json", *jsonMode, "print JSON without interactive prompts")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 || req.Root == "" || req.File == "" || req.Browser == "" {
		out.Error = "INVALID_ARGUMENTS"
		return out
	}
	if *jsonMode {
		prompt = io.Discard
	}
	id, err := plan.Record(ctx, req, menuPicker(input, prompt))
	if err != nil {
		out.Error = err.Error()
	} else {
		out.RecordingID = id
	}
	return out
}

// menuPicker reads one short line at a time, never a field value. After a
// successful choice the next prompt reflects what is now on the actual page.
// Only one read can be pending. On cancellation the CLI closes the browser and exits.
func menuPicker(input io.Reader, prompt io.Writer) browser.Pick {
	lines := bufio.NewScanner(input)
	lines.Buffer(make([]byte, 16), 16)
	return func(ctx context.Context, options []browser.Option, count int) int {
		var b strings.Builder
		if count == 0 {
			b.WriteString("Opening check passed. Choose a number and press Enter. Use each action once within three minutes.\n")
		} else if len(options) == 0 {
			fmt.Fprintf(&b, "Completed %d. No more actions are available.\n", count)
		} else {
			fmt.Fprintf(&b, "Completed %d. Choose the next action or finish.\n", count)
		}
		for _, option := range options {
			fmt.Fprintf(&b, "  %d. %s (%s)\n", option.Number, option.Label, option.Action)
		}
		if count > 0 {
			b.WriteString("  0. Check the final result and save if it passes\n")
		}
		b.WriteString("  q. Discard this visit\n> ")
		if _, err := io.WriteString(prompt, b.String()); err != nil {
			return -1
		}
		next := make(chan int, 1)
		go func() {
			choice := -1
			if lines.Scan() {
				answer := strings.TrimSpace(lines.Text())
				if n, err := strconv.Atoi(answer); err == nil && strconv.Itoa(n) == answer && n >= 0 && n <= 10 {
					choice = n
				}
			}
			next <- choice
		}()
		select {
		case <-ctx.Done():
			return -1
		case choice := <-next:
			return choice
		}
	}
}

// recordingHint gives a practical next step without echoing input. For example,
// a short recording ID can open a review but cannot approve an action.
func recordingHint(command, code string) string {
	switch code {
	case "RECORDING_APPROVAL_REQUIRED":
		return "Review the menu with plan first. To record, include --target, --approve with the menu fingerprint and --save."
	case "RECORDING_CANCELLED":
		return "Visit discarded. Nothing was recorded. To try again, enter one listed number at a time."
	case "TEST_TIMEOUT", "CANCELLED":
		if command == "record" {
			return "Nothing was recorded. Check that the local page is ready and finish the visit within three minutes."
		}
	case "REPLAY_TARGET_CHANGED":
		if command == "record" {
			return "A control changed while you were choosing. Nothing was recorded. Check its label and purpose before trying again."
		}
	case "RECORDING_CHOICE_DENIED", "NO_RECORDABLE_CONTROLS":
		return "Nothing was recorded. Only available, unused choices can run. Check the page and menu before starting again."
	case "RECORDING_INVALID":
		return "Check the 32-character recording ID and the original project folder. Record again if the saved file changed."
	case "RECORDING_PLAN_MISMATCH":
		return "The menu differs from the one you recorded. Use the original menu or review the changes and record again."
	case "RECORDING_BROWSER_MISMATCH":
		return "Use the browser shown in the recording review or record again with the new browser."
	case "RECORDING_SCOPE_DENIED":
		return "Use an Americano 1.8 menu and a supported browser. Leave out extra permissions, form discovery and screenshots."
	case "RECORDING_REQUIRED":
		return "Use record with a 1.8 menu, then review it with plan --recording ID before replay."
	case "APPROVAL_MISMATCH", "APPROVAL_REQUIRED":
		if command == "replay" {
			return "Check the target. Review with plan --recording ID and use the full Replay SHA-256 for --approve."
		}
		if command == "record" {
			return "Check the target and review the menu with plan again. Use its full SHA-256 for --approve."
		}
	case "TEXT_MISMATCH", "SCREEN_ERROR":
		if command == "record" {
			return "The page did not pass the opening or final check. Nothing was recorded. Check the expected result and try again."
		}
	}
	return ""
}

// replayText explains the order without revealing sample answers. The first
// action is step 2 because step 1 always checks the starting screen.
func replayText(r *plan.ReplayReview) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Review only | %s | %s | %s%s\nMenu SHA-256: %s\n", r.ID, r.Browser, strings.TrimSuffix(r.Target, "/"), r.Path, r.PlanHash)
	b.WriteString("1. Check the opening result\n")
	for i, a := range r.Actions {
		fmt.Fprintf(&b, "%d. %s (%s, choice %d)\n", i+2, a.Label, a.Action, a.Number)
	}
	fmt.Fprintf(&b, "%d. Check the final result and audit the page\n", len(r.Actions)+2)
	fmt.Fprintf(&b, "Values hidden. Compare with your original menu. A changed control stops replay.\nReplay SHA-256: %s", r.Hash)
	return b.String()
}
