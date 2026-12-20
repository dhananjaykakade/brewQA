package plan

// A draft is a list of suggested checks for review. Discovering /help makes it eligible for a
// plan, but nobody has visited it yet.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/discovery"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// Proposal is a host assistant's suggested page check. It has no permission
// fields, commands, request bodies, sessions or filesystem destinations.
//
// For example, an assistant may suggest that /help should return 200.
type Proposal struct {
	// Path must match an exact page discovered in the selected project.
	Path string `json:"path"`
	// Status is the response a person expects that page to return.
	Status int `json:"status"`
	// Steps describes actions to take and what the last step should verify.
	Steps []browser.Step `json:"steps,omitempty"`
	// Assets names extra resources such as the script behind the greeting button.
	Assets []string `json:"assets,omitempty"`
	// Audit asks to include page diagnostics in the draft.
	Audit bool `json:"audit,omitempty"`
	// Capture suggests a screenshot. Taking it later needs separate permission.
	Capture bool `json:"capture,omitempty"`
	// RuleCase labels an owner-supplied scenario, for example an invalid group size.
	RuleCase string `json:"ruleCase,omitempty"`
	// ErrorTestID is the owner's failure marker, for example an order error banner.
	ErrorTestID string `json:"errorTestId,omitempty"`
}

// Proposals reads a bounded list of suggestions and rejects ambiguous or unknown fields before
// building tasks.
func Proposals(data []byte) ([]Proposal, bool) {
	if len(data) > maxPlanBytes || !json.Valid(data) || !validKeys(json.NewDecoder(bytes.NewReader(data)), 0, "") {
		return nil, false
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var checks []Proposal
	if d.Decode(&checks) != nil || len(checks) == 0 || len(checks) > maxTasks {
		return nil, false
	}
	return checks, true
}

// DraftOptions combines the local address and optional package with requested checks. A person
// can also ask for an audit of every selected page.
type DraftOptions struct {
	Target, Package string
	Checks          []Proposal
	Audit, Capture  bool
}

// Draft never writes, starts an application or issues a request. Only static
// page candidates from a single package may be selected by a host.
//
// When no checks are supplied, each eligible page gets a proposed 200 check. A link to an
// undiscovered page stops the draft.
func Draft(ctx context.Context, root *os.Root, opts DraftOptions) (Review, error) {
	if !httpcheck.Allowed(opts.Target, "/") {
		return Review{}, errors.New("TARGET_DENIED")
	}
	project, err := discovery.Inspect(ctx, root)
	if err != nil {
		return Review{}, err
	}
	if opts.Package != "" {
		found := false
		for _, member := range project.Packages {
			if member.Directory == opts.Package {
				project = member.Project
				found = true
				break
			}
		}
		if !found {
			return Review{}, errors.New("PACKAGE_UNKNOWN")
		}
	}
	pages := map[string]bool{}
	checks := opts.Checks
	for _, r := range project.Routes {
		if r.Kind != "page" || r.Dynamic || pages[r.Path] || !httpcheck.Allowed(opts.Target, r.Path) {
			continue
		}
		pages[r.Path] = true
		if opts.Checks == nil {
			checks = append(checks, Proposal{Path: r.Path, Status: 200})
		}
	}
	if len(checks) == 0 {
		return Review{}, errors.New("NO_STATIC_PAGES")
	}
	if len(checks) > maxTasks {
		return Review{}, errLimit
	}
	doc := Document{SchemaVersion: "1.4", ID: "page-checks", Target: opts.Target, Profile: "americano"}
	required := true
	for i, check := range checks {
		if !pages[check.Path] {
			return Review{}, errors.New("PAGE_NOT_DISCOVERED")
		}
		if (check.Assets != nil && len(check.Assets) == 0) || (check.Steps != nil && len(check.Steps) == 0) {
			return Review{}, errInvalid
		}
		t := Task{ID: "page-" + strconv.Itoa(i+1), Kind: "api", Method: "GET", Path: check.Path, Expect: httpcheck.Expectation{Status: check.Status}, TimeoutMS: 5000, Required: &required, DependsOn: []string{}, Audit: opts.Audit || check.Audit, Assets: check.Assets, Steps: check.Steps}
		if opts.Capture || check.Capture {
			t.Visual = &visual.Spec{Mode: "capture"}
		}
		if t.Audit || t.Visual != nil || len(t.Steps) > 0 {
			t.Kind = "browser"
			t.TimeoutMS = 15000
			for _, step := range t.Steps {
				if browser.FormAction(step.Action) && doc.SchemaVersion == "1.4" {
					// Require an explicit audit. Drafts never add inspection or submission grants.
					doc.SchemaVersion = "1.5"
				}
				if step.Action == "follow" && (step.Value == nil || !pages[*step.Value]) {
					return Review{}, errors.New("PAGE_NOT_DISCOVERED")
				}
			}
		}
		if check.RuleCase != "" {
			doc.SchemaVersion = "1.6"
			t.RuleCase = check.RuleCase
		}
		if check.ErrorTestID != "" {
			doc.SchemaVersion = "1.7"
			t.ErrorTestID = check.ErrorTestID
		}
		doc.Tasks = append(doc.Tasks, t)
	}
	data, err := json.Marshal(doc)
	if err != nil || len(data) > maxPlanBytes {
		return Review{}, errLimit
	}
	return parse(data)
}
