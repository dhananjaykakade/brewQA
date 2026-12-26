package browser

// Browser checks use a new temporary session for each task. A passed greeting cannot leave a
// signed-in profile for the next test.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// Step describes a single action or expectation. For example, fill the name box with Sam and
// then check for the greeting.
type Step struct {
	// Action chooses what to do, for example fill, click or expectText.
	Action string `json:"action"`
	// TestID matches a control marked by the page, such as data-testid="name".
	TestID string `json:"testId"`
	// Value holds the text to enter or compare. Clicking a button needs no value.
	Value *string `json:"value,omitempty"`
}

var (
	// testID accepts simple names like order-total for locating controls.
	testID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	// literal limits typed and expected text to 128 printable characters.
	literal = regexp.MustCompile(`^[ -~]{1,128}$`)
)

// Supported recognizes the browser names Chrome, Chromium and Edge in lowercase. A file path is
// never accepted as a browser name.
func Supported(name string) bool {
	return name == "chrome" || name == "chromium" || name == "edge"
}

// Valid rejects unknown actions, missing assertions and ambiguous asset scopes.
//
// For example, a click alone cannot show that an order was accepted. The plan must specify an
// observable outcome.
func Valid(target, route string, assets []string, steps []Step) bool {
	return ValidScope(target, route, assets, steps, false)
}

// ValidScope checks the exact page, extra files and steps allowed in one visit. A page audit
// can stand on its own even when no button needs pressing.
// An explicit final page audit or screenshot can run without an interaction.
func ValidScope(target, route string, assets []string, steps []Step, observe bool) bool {
	return validScope(target, route, assets, steps, observe, false)
}

// ValidFormScope keeps the new permissions separate from older plans. A journey must end
// with a check, for example a comparison of the message after a local submission rehearsal.
func ValidFormScope(target, route string, assets []string, steps []Step) bool {
	return validScope(target, route, assets, steps, false, true)
}

// Submits identifies a reviewed rehearsal, even when a later step checks the result.
func Submits(steps []Step) bool {
	return slices.ContainsFunc(steps, func(s Step) bool { return s.Action == "submit" })
}

// FormAction marks actions introduced in 1.5. A draft containing expectValidity must
// use the same version as the execution policy that checks it.
func FormAction(action string) bool {
	switch action {
	case "expectHidden", "expectRequired", "expectValidity", "toggle", "submit":
		return true
	}
	return false
}

// validScope verifies each step before a browser starts. A required-field check takes
// true or false, whereas a submit action cannot attach any answer or destination.
func validScope(target, route string, assets []string, steps []Step, observe, journey bool) bool {
	if !httpcheck.Allowed(target, route) || len(assets) > 16 || len(steps) == 0 && !observe || len(steps) > 12 || len(steps) > 0 && !assertion(steps[len(steps)-1].Action) {
		return false
	}
	seen := map[string]bool{route: true}
	for _, path := range assets {
		if seen[path] || !httpcheck.Allowed(target, path) {
			return false
		}
		seen[path] = true
	}
	current := route
	for _, step := range steps {
		if !testID.MatchString(step.TestID) || !journey && FormAction(step.Action) {
			return false
		}
		switch step.Action {
		case "click", "expectVisible", "expectHidden", "toggle", "submit":
			if step.Value != nil {
				return false
			}
		case "follow":
			if step.Value == nil || !httpcheck.Allowed(target, *step.Value) || *step.Value == current || (seen[*step.Value] && *step.Value != route) {
				return false
			}
			current = *step.Value
		case "expectChecked", "expectRequired":
			if step.Value == nil || (*step.Value != "true" && *step.Value != "false") {
				return false
			}
		case "expectValidity":
			if step.Value == nil {
				return false
			}
			if *step.Value != "valid" && *step.Value != "invalid" && !nativeReason(*step.Value) {
				return false
			}
		case "fill", "select", "expectValue", "expectText":
			if step.Value == nil || !literal.MatchString(*step.Value) || strings.TrimSpace(*step.Value) == "" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// assertion identifies a step that verifies an outcome. Checking whether a box is selected
// qualifies, while clicking the box does not.
func assertion(action string) bool {
	switch action {
	case "expectText", "expectVisible", "expectChecked", "expectValue", "expectHidden", "expectRequired", "expectValidity":
		return true
	}
	return false
}

// ValidLegacy preserves the 1.1 action vocabulary and review hashes.
//
// A checklist written for version 1.1 cannot silently gain a newer action such as following a
// link.
func ValidLegacy(steps []Step) bool {
	for _, s := range steps {
		switch s.Action {
		case "click", "fill", "expectText":
		default:
			return false
		}
	}
	return true
}

// problem pairs a result with a short reason. A missing element can be reported without
// revealing any text from the page.
// Only fixed codes cross the boundary. Raw protocol messages can contain
// document contents, typed input, browser profile paths and console logs.
type problem struct{ outcome, code string }

// Error returns only the safe reason code. This keeps browser messages out of the terminal.
func (p problem) Error() string { return p.code }

// Run returns a sanitized result and the one-based failing step, if any.
// Each task gets a new process, including when a prior result is retested.
//
// If the third step fails, the result points to step 3 so the reviewer can find it in the plan.
func Run(parent context.Context, name, target, route string, assets []string, steps []Step) (result httpcheck.Result, failedStep int) {
	return Observe(parent, name, target, route, assets, steps, nil)
}

// Observe runs the approved sequence with a deadline and any requested page checks. A failed
// text assertion stays the primary result even when a screenshot is also requested.
func Observe(parent context.Context, name, target, route string, assets []string, steps []Step, o *Observation) (result httpcheck.Result, failedStep int) {
	observe := o != nil && (o.Audit || o.Capture)
	journey := o != nil && o.Journey
	start := time.Now()
	defer func() { result.DurationMS = time.Since(start).Milliseconds() }()
	result.Expected = 200
	if o != nil && o.Replay != nil && !validReplay(o, steps) {
		result.Outcome, result.Code = "BLOCKED", "BROWSER_SCOPE_DENIED"
		return
	}
	if o != nil && o.ErrorTestID != "" {
		o.Matched = 0
		if !journey || o.Rule != nil || NewWorkflow(o.ErrorTestID, steps) == nil {
			result.Outcome, result.Code = "BLOCKED", "BROWSER_SCOPE_DENIED"
			return
		}
	}
	if o != nil && o.Rule != nil {
		// The observation must describe the reviewed final step, never a previous pass.
		expected := NewRule(o.Rule.Case, steps)
		if !journey || expected == nil || *expected != *o.Rule {
			result.Outcome, result.Code = "BLOCKED", "BROWSER_SCOPE_DENIED"
			return
		}
	}
	if !Supported(name) || !journey && !ValidScope(target, route, assets, steps, observe) ||
		journey && (!o.Audit || o.Capture || !ValidFormScope(target, route, assets, steps) || Submits(steps) && !o.AllowSubmit) {
		result.Outcome, result.Code = "BLOCKED", "BROWSER_SCOPE_DENIED"
		return
	}
	limit := 15 * time.Second
	if o != nil && o.recorder != nil {
		// A person may take time to choose. Automated replays retain the ordinary deadline.
		limit = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	err := withBrowser(ctx, name, func(c *client) error {
		page := newPage(c, target, route, assets)
		page.observe = observe
		page.journey = journey
		if journey {
			page.errorTestID = o.ErrorTestID
		}
		if err := page.open(); err != nil {
			result.Actual = page.status
			return err
		}
		result.Actual = page.status
		track := journey && o.CollectForms
		if track {
			if err := page.observePage(o, 0, "", false); err != nil {
				return err
			}
		}
		for i, step := range steps {
			if i == 1 && o != nil && o.recorder != nil {
				if err := o.recorder.choose(page); err != nil {
					return err
				}
			}
			if o != nil && o.Replay != nil && i > 0 && i < len(steps)-1 {
				page.guard = o.Replay[i-1].Stamp
			}
			var err error
			if journey && o.Rule != nil && i+1 == len(steps) {
				err = page.compareRule(step, o.Rule)
			} else {
				err = page.perform(step)
			}
			page.guard = ""
			if err != nil {
				result.Actual = page.status
				failedStep = i + 1
				// Preserve the primary assertion failure even if capture is unavailable.
				var failure problem
				if observe && errors.As(err, &failure) && failure.outcome == "FAIL" && assertion(step.Action) {
					return errors.Join(err, page.observePage(o, i+1, step.Action, true))
				}
				return err
			}
			if page.errorTestID != "" && step.Action == "expectText" {
				o.Matched++
			}
			if track && i+1 < len(steps) {
				if err := page.observePage(o, i+1, step.Action, false); err != nil {
					return err
				}
			}
		}
		if observe {
			last := ""
			if len(steps) > 0 {
				last = steps[len(steps)-1].Action
			}
			if err := page.observePage(o, len(steps), last, true); err != nil {
				return err
			}
		}
		if o != nil && o.Sample != nil {
			return c.sample(o.Sample)
		}
		return nil
	})
	result.Outcome = "ERROR"
	var p problem
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		result.Code = "CANCELLED"
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Code = "TEST_TIMEOUT"
	case errors.As(err, &p):
		result.Outcome, result.Code = p.outcome, p.code
	case errors.Is(err, errMissing):
		result.Code = "BROWSER_MISSING"
	case errors.Is(err, errDebugDenied):
		result.Code = "BROWSER_DEBUG_DENIED"
	case errors.Is(err, errProtocol):
		result.Code = "BROWSER_PROTOCOL"
	case errors.Is(err, errProfileCleanup):
		result.Code = "BROWSER_PROFILE_CLEANUP"
	case err != nil:
		result.Code = "BROWSER_UNAVAILABLE"
	default:
		result.Outcome = "PASS"
	}
	return
}
