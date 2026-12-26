// Package connection asks for one local decision about an already validated
// plan. For example, a discount check can use Chrome without saving a report.
package connection

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// permission defines both the checkbox and its validation. For example, a
// screenshot needs separate permission to capture the page and to save it.
type permission struct {
	Key, Label, Detail string
	Optional           bool
}

// page contains the operator's choices, in execution order. A form posted by
// the browser can never substitute a folder, target, browser or plan.
type page struct {
	Root, File, Target, PlanID, Hash string
	RetestOf                         string
	Selected                         []string
	Total                            int
	Tasks                            []plan.Task
	Permissions                      []permission
}

// Review returns only the grants the person actually chose. For example, an
// unchecked optional report leaves Save false. The caller must still run the
// original file through plan.RunRoot, which checks its fingerprint again.
func Review(ctx context.Context, terminal io.Writer, req plan.Request, review plan.Review) (plan.Request, error) {
	p, err := preview(req, review)
	if err != nil {
		return plan.Request{}, err
	}
	choices, err := ask(ctx, terminal, p)
	if err != nil {
		return plan.Request{}, err
	}
	if choices.Get("decision") == "cancel" {
		return plan.Request{}, errors.New("CONNECTION_CANCELLED")
	}
	return plan.Request{
		Root: req.Root, File: req.File, Target: req.Target, Browser: req.Browser, Version: req.Version,
		RetestOf: req.RetestOf, Only: req.Only,
		Approved: review.Hash, Profile: review.Plan.Profile, Save: choices.Has("save"),
		Permissions: plan.Permissions{Submit: choices.Has("submit"), Screenshots: choices.Has("capture")},
	}, nil
}

// preview accepts only existing local pages. A plan containing even one
// startup, sign-in, API or recording task needs its own separate CLI flow.
func preview(req plan.Request, review plan.Review) (page, error) {
	if req.Target != review.Plan.Target {
		return page{}, errors.New("APPROVAL_MISMATCH")
	}
	p := page{
		Root: req.Root, File: req.File, Target: req.Target, PlanID: review.Plan.ID, Hash: review.Hash,
		RetestOf: req.RetestOf, Selected: req.Only, Total: len(review.Plan.Tasks),
	}
	tasks := make(map[string]plan.Task, p.Total)
	var hasBrowser bool
	for _, task := range review.Plan.Tasks {
		switch task.Kind {
		case "http":
		case "browser":
			if len(task.Choices) != 0 {
				return page{}, errors.New("CONNECTION_SCOPE_DENIED")
			}
			hasBrowser = true
		default:
			return page{}, errors.New("CONNECTION_SCOPE_DENIED")
		}
		tasks[task.ID] = task
	}
	if hasBrowser && !browser.Supported(req.Browser) || !hasBrowser && req.Browser != "" {
		return page{}, errors.New("PROFILE_SCOPE_MISMATCH")
	}
	// Ask only for access needed by the displayed selection and its
	// prerequisites. For example, an omitted screenshot needs no grant.
	var needsBrowser, submit, capture bool
	for _, id := range review.Order {
		task := tasks[id]
		p.Tasks = append(p.Tasks, task)
		needsBrowser = needsBrowser || task.Kind == "browser"
		submit = submit || browser.Submits(task.Steps)
		capture = capture || task.Visual != nil
	}
	p.Permissions = append(p.Permissions, permission{
		Key: "visit", Label: "Visit the listed pages", Detail: "Only use a test app you control. Even opening a page can change data.",
	})
	if needsBrowser {
		names := map[string]string{"chrome": "Chrome", "chromium": "Chromium", "edge": "Edge"}
		p.Permissions = append(p.Permissions, permission{
			Key: "browser", Label: "Use a fresh " + names[req.Browser] + " session", Detail: "Run the listed steps with a temporary profile, separate from your usual browser.",
		})
	}
	if submit {
		p.Permissions = append(p.Permissions, permission{
			Key: "submit", Label: "Rehearse form submission", Detail: "The page can react to the submit event. BrewQA blocks the form request.",
		})
	}
	if capture {
		p.Permissions = append(p.Permissions, permission{
			Key: "capture", Label: "Take screenshots", Detail: "Images can include private details. Review the page and use invented data.",
		})
	}
	p.Permissions = append(p.Permissions, permission{
		Key: "save", Label: "Save a local report", Detail: "Write results to .brewqa/runs inside this folder.", Optional: !capture,
	})
	return p, nil
}

// valid checks the exact fields again on the runner. A missing grant, duplicate
// decision or extra field such as target cannot turn a review into approval.
func (p page) valid(values url.Values) bool {
	count := 1
	cancel := values.Get("decision") == "cancel"
	if len(values["decision"]) != 1 || (!cancel && values.Get("decision") != "approve") {
		return false
	}
	for _, grant := range p.Permissions {
		if values.Has(grant.Key) {
			if len(values[grant.Key]) != 1 || values.Get(grant.Key) != "yes" {
				return false
			}
			count++
		} else if !cancel && !grant.Optional {
			return false
		}
	}
	return len(values) == count
}

// stepText keeps each control ID and exact input visible. For example, filling
// a discount with "10" and expecting a total of "$36.00" are different actions.
func stepText(step browser.Step) string {
	verbs := map[string]string{
		"fill": "Fill", "click": "Click", "follow": "Follow", "toggle": "Toggle",
		"select": "Select in", "submit": "Rehearse submission with",
		"expectVisible": "Check that this is visible", "expectHidden": "Check that this is hidden",
		"expectText": "Check text in", "expectValue": "Check value in",
		"expectChecked": "Check selection of", "expectRequired": "Check required state of",
		"expectValidity": "Check validation of",
	}
	text := verbs[step.Action] + " " + step.TestID
	if step.Value != nil {
		text += fmt.Sprintf(" → %q", *step.Value)
	}
	return text
}
