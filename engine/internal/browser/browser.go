package browser

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

type Step struct {
	Action string  `json:"action"`
	TestID string  `json:"testId"`
	Value  *string `json:"value,omitempty"`
}

var (
	testID  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	literal = regexp.MustCompile(`^[ -~]{1,128}$`)
)

func Supported(name string) bool {
	return name == "chrome" || name == "chromium" || name == "edge"
}

// Valid rejects unknown actions, missing assertions and ambiguous asset scopes.
func Valid(target, route string, assets []string, steps []Step) bool {
	return ValidScope(target, route, assets, steps, false)
}

// An explicit final page audit or screenshot can run without an interaction.
func ValidScope(target, route string, assets []string, steps []Step, observe bool) bool {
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
		if !testID.MatchString(step.TestID) {
			return false
		}
		switch step.Action {
		case "click", "expectVisible":
			if step.Value != nil {
				return false
			}
		case "follow":
			if step.Value == nil || !httpcheck.Allowed(target, *step.Value) || *step.Value == current || (seen[*step.Value] && *step.Value != route) {
				return false
			}
			current = *step.Value
		case "expectChecked":
			if step.Value == nil || (*step.Value != "true" && *step.Value != "false") {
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

func assertion(action string) bool {
	switch action {
	case "expectText", "expectVisible", "expectChecked", "expectValue":
		return true
	}
	return false
}

// ValidLegacy preserves the 1.1 action vocabulary and review hashes.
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

// Only fixed codes cross the boundary. Raw protocol messages can contain
// document contents, typed input, browser profile paths and console logs.
type problem struct{ outcome, code string }

func (p problem) Error() string { return p.code }

// Run returns a sanitized result and the one-based failing step, if any.
// Each task gets a new process, including when a prior result is retested.
func Run(parent context.Context, name, target, route string, assets []string, steps []Step) (result httpcheck.Result, failedStep int) {
	return Observe(parent, name, target, route, assets, steps, nil)
}
func Observe(parent context.Context, name, target, route string, assets []string, steps []Step, o *Observation) (result httpcheck.Result, failedStep int) {
	observe := o != nil && (o.Audit || o.Capture)
	start := time.Now()
	defer func() { result.DurationMS = time.Since(start).Milliseconds() }()
	result.Expected = 200
	if !Supported(name) || !ValidScope(target, route, assets, steps, observe) {
		result.Outcome, result.Code = "BLOCKED", "BROWSER_SCOPE_DENIED"
		return
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	err := withBrowser(ctx, name, func(c *client) error {
		page := newPage(c, target, route, assets)
		page.observe = observe
		if err := page.open(); err != nil {
			result.Actual = page.status
			return err
		}
		result.Actual = page.status
		for i, step := range steps {
			if err := page.perform(step); err != nil {
				result.Actual = page.status
				failedStep = i + 1
				// Preserve the primary assertion failure even if capture is unavailable.
				var failure problem
				if observe && errors.As(err, &failure) && failure.outcome == "FAIL" && assertion(step.Action) {
					return errors.Join(err, page.observePage(o))
				}
				return err
			}
		}
		if observe {
			if err := page.observePage(o); err != nil {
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
	case err != nil:
		result.Code = "BROWSER_UNAVAILABLE"
	default:
		result.Outcome = "PASS"
	}
	return
}
