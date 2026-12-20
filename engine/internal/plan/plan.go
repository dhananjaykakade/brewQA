// Package plan reviews bounded HTTP and browser plans and executes approved snapshots.
package plan

// A plan is a checklist for one local address. BrewQA reads it, checks its rules and shows the
// order and fingerprint a person can review before deciding whether to run it.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/lifecycle"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

const (
	// maxPlanBytes limits a plan file to 64 KiB before decoding.
	maxPlanBytes = 64 << 10
	// maxTasks limits a plan to sixteen checks, including their prerequisites.
	maxTasks = 16
	// maxTimeoutMS sets the maximum wait for an individual basic HTTP task.
	maxTimeoutMS = 5000
)

var (
	// errInput signals an unreadable plan file.
	errInput = errors.New("PLAN_UNREADABLE")
	// errInvalid means the plan contains invalid fields or combinations.
	errInvalid = errors.New("PLAN_INVALID")
	// errLimit identifies a plan exceeding a supported size or count.
	errLimit = errors.New("PLAN_LIMIT")
	// errGraph flags missing or circular dependencies between checks.
	errGraph = errors.New("INVALID_DEPENDENCIES")
	// identifier accepts a short name such as checkout-smoke for a plan or task.
	identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
)

// Document holds the plan version, name, target, profile and tasks. A small smoke test might
// list just the home page.
type Document struct {
	// SchemaVersion selects the rules for reading the file. Version 1.4 supports page audits.
	SchemaVersion string `json:"schemaVersion"`
	// ID names the whole checklist, for example greeting-smoke.
	ID string `json:"planId"`
	// Target sets the one local server and port that the plan may contact.
	Target string `json:"target"`
	// Profile chooses the basic Espresso checks or the broader Americano task set.
	Profile string `json:"profile"`
	// Tasks lists the checks to review together before running any of them.
	Tasks []Task `json:"tasks"`
}

// Suite identifies versions that keep the kind of each task in saved results. For instance,
// a 1.5 browser retest must match the original task kind and number of actions.
func (d Document) Suite() bool {
	return d.SchemaVersion == "1.3" || d.SchemaVersion == "1.4" || d.formVisit()
}

// formVisit limits forms, rules and workflows to audited browser visits.
// For example, a checkout rehearsal cannot include an API write or a screenshot.
func (d Document) formVisit() bool {
	return d.SchemaVersion == "1.5" || d.SchemaVersion == "1.6" || d.SchemaVersion == "1.7" || d.SchemaVersion == "1.8"
}

// Task describes one check and its prerequisites. A page that needs an app can depend on the
// step that starts it.
type Task struct {
	// ID names this check so later tasks can refer to it.
	ID string `json:"id"`
	// Kind selects the operation, such as a browser visit or a local build.
	Kind string `json:"kind"`
	// Method states how to contact a route. For example, GET asks for a page.
	Method string `json:"method,omitempty"`
	// Path identifies the page within the target, such as /options.
	Path string `json:"path,omitempty"`
	// Expect defines success, such as receiving 404 for a deliberately missing page.
	Expect httpcheck.Expectation `json:"expect"`
	// TimeoutMS sets the time limit in milliseconds. A value of 5000 allows five seconds.
	TimeoutMS int `json:"timeoutMs"`
	// DependsOn lists the checks that must pass before this one can proceed.
	DependsOn []string `json:"dependsOn"`
	// Required records an explicit choice. A missing choice is different from false.
	Required *bool `json:"required"`
	// Assets lists additional files the browser can load, such as /greeting.js.
	Assets []string `json:"assets,omitempty"`
	// Steps keeps the actions and comparisons in order, such as type, click and check.
	Steps []browser.Step `json:"steps,omitempty"`
	// Command identifies the reviewed local program for a build or startup step.
	Command *lifecycle.Command `json:"command,omitempty"`
	// Body lists the synthetic fields for an approved API request.
	Body []httpcheck.Field `json:"body,omitempty"`
	// Session names the earlier login to use for this request.
	Session string `json:"session,omitempty"`
	// Cookie names the cookie the test server should issue at login. Its value stays private.
	Cookie string `json:"cookie,omitempty"`
	// Audit requests checks on the final page, including a search for missing labels.
	Audit bool `json:"audit,omitempty"`
	// Visual requests a screenshot or a comparison with an earlier picture.
	Visual *visual.Spec `json:"visual,omitempty"`
	// RuleCase names the example the owner chose, such as a boundary at two guests.
	RuleCase string `json:"ruleCase,omitempty"`
	// ErrorTestID names the workflow error panel, for example order-error.
	ErrorTestID string `json:"errorTestId,omitempty"`
	// Choices lets a tester pick an order, for example milk before decaf. Only 1.8 accepts it.
	Choices []browser.Choice `json:"choices,omitempty"`
}

// Review describes the checks in the file. It never grants permission to execute.
//
// For example, the order may show a startup task ahead of a page listed first in the file.
type Review struct {
	// Plan holds the checked instructions the person can read before approval.
	Plan Document `json:"plan"`
	// Hash is their fingerprint. Approving a different fingerprint stops the run.
	Hash string `json:"sha256"`
	// Order shows the actual task order after prerequisites are taken into account.
	Order []string `json:"executionOrder"`
}

// readFile accepts a regular JSON file inside the chosen folder. A file larger than 64 KiB is
// refused before it can become a plan.
func readFile(root *os.Root, name string) ([]byte, error) {
	if !filepath.IsLocal(name) || !fs.ValidPath(filepath.ToSlash(name)) || filepath.Ext(name) != ".json" {
		return nil, errors.New("PLAN_PATH_DENIED")
	}
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPlanBytes {
		if err == nil && info.Size() > maxPlanBytes {
			return nil, errLimit
		}
		return nil, errInput
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, errInput
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxPlanBytes+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return nil, errInput
	}
	if len(data) > maxPlanBytes {
		return nil, errLimit
	}
	return data, nil
}

// Load normalizes the typed plan, retaining array order and every assertion.
//
// Changing indentation alone should leave the fingerprint unchanged.
func Load(dir, name string) (Review, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Review{}, errInput
	}
	review, err := LoadRoot(root, name)
	if closeErr := root.Close(); closeErr != nil {
		return Review{}, errInput
	}
	return review, err
}

// LoadRoot pins the caller's pre-opened workspace across a local MCP session.
//
// Every file name in this session is resolved inside that already selected folder.
func LoadRoot(root *os.Root, name string) (Review, error) {
	data, err := readFile(root, name)
	if err != nil {
		return Review{}, err
	}
	review, err := parse(data)
	if err != nil {
		return Review{}, err
	}
	for _, task := range review.Plan.Tasks {
		if task.Visual != nil && task.Visual.Mode == "compare" {
			if _, err := evidence.Baseline(root, review.Plan.ID, task.ID, "", *task.Visual); err != nil {
				return Review{}, err
			}
		}
		if task.Command != nil {
			if err := lifecycle.Check(root, *task.Command); err != nil {
				return Review{}, err
			}
		}
	}
	return review, nil
}

// parse checks the version, capabilities and task relationships before calculating a
// fingerprint. A changed expected status changes that fingerprint.
func parse(data []byte) (Review, error) {
	if !utf8.Valid(data) || !validKeys(json.NewDecoder(bytes.NewReader(data)), 0, "") {
		return Review{}, errInvalid
	}
	var p Document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		return Review{}, errInvalid
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return Review{}, errInvalid
	}
	interactive := (p.SchemaVersion == "1.1" || p.SchemaVersion == "1.2") && p.Profile == "americano"
	suite := p.Suite() && p.Profile == "americano"
	journey := p.formVisit()
	if !suite && !interactive && (p.SchemaVersion != "1.0" || p.Profile != "espresso") {
		return Review{}, errors.New("UNSUPPORTED_PLAN")
	}
	if len(p.Tasks) > maxTasks || ((interactive || journey) && len(p.Tasks) > 4) {
		return Review{}, errLimit
	}
	if !identifier.MatchString(p.ID) || len(p.Tasks) == 0 {
		return Review{}, errInvalid
	}
	for _, t := range p.Tasks {
		if !identifier.MatchString(t.ID) || t.Required == nil || t.DependsOn == nil {
			return Review{}, errInvalid
		}
		if p.SchemaVersion == "1.6" {
			if browser.NewRule(t.RuleCase, t.Steps) == nil {
				return Review{}, errInvalid
			}
		} else if t.RuleCase != "" {
			return Review{}, errInvalid
		}
		if p.SchemaVersion == "1.8" {
			if len(p.Tasks) != 1 || !*t.Required || len(t.DependsOn) != 0 ||
				!browser.ValidMenu(p.Target, t.Path, t.Assets, t.ErrorTestID, t.Steps, t.Choices) {
				return Review{}, errInvalid
			}
		} else if t.Choices != nil {
			return Review{}, errInvalid
		} else if p.SchemaVersion == "1.7" {
			if browser.NewWorkflow(t.ErrorTestID, t.Steps) == nil {
				return Review{}, errInvalid
			}
		} else if t.ErrorTestID != "" {
			return Review{}, errInvalid
		}
		if journey {
			// Only audited form visits. No API tasks, background processes or screenshots.
			if t.Kind != "browser" || !t.Audit || t.Visual != nil || len(t.DependsOn) > 3 || t.Assets != nil && len(t.Assets) == 0 {
				return Review{}, errInvalid
			}
		} else if t.Visual != nil || t.Audit {
			if p.SchemaVersion != "1.4" || t.Kind != "browser" || t.Visual != nil && !t.Visual.Valid() {
				return Review{}, errInvalid
			}
		}
		if suite {
			if err := validateSuite(p.Target, t, journey); err != nil {
				return Review{}, err
			}
			continue
		}
		if t.Command != nil || t.Body != nil || t.Session != "" || t.Cookie != "" || !t.Expect.Plain() || t.Method != "GET" || t.Expect.Status < 200 || t.Expect.Status > 599 {
			return Review{}, errInvalid
		}
		limit := maxTimeoutMS
		if interactive {
			limit = 15000
			if (p.SchemaVersion == "1.1" && !browser.ValidLegacy(t.Steps)) || t.Kind != "browser" || t.Expect.Status != 200 || !browser.Valid(p.Target, t.Path, t.Assets, t.Steps) {
				return Review{}, errInvalid
			}
		} else if t.Kind != "http" || t.Assets != nil || t.Steps != nil {
			return Review{}, errInvalid
		}
		if t.TimeoutMS < 1 || t.TimeoutMS > limit {
			return Review{}, errLimit
		}
		if !strings.HasPrefix(p.Target, "http://") || !httpcheck.Allowed(p.Target, t.Path) {
			return Review{}, errors.New("TARGET_DENIED")
		}
	}
	order, err := schedule(p.Tasks)
	if err != nil {
		return Review{}, err
	}
	if suite {
		if err := validateOrder(p.Tasks, order); err != nil {
			return Review{}, err
		}
	}
	normalized, err := json.Marshal(p)
	if err != nil {
		return Review{}, errInvalid
	}
	sum := sha256.Sum256(normalized)
	return Review{Plan: p, Order: order, Hash: hex.EncodeToString(sum[:])}, nil
}

// validKeys checks the exact spelling of each field and rejects duplicates. Two different
// spellings of status cannot override each other.
// encoding/json accepts duplicates and case-insensitive aliases. Reject both before
// decoding the strict typed document. Response assertions are the deepest leaves.
func validKeys(d *json.Decoder, depth int, key string) bool {
	if depth > 6 {
		return false
	}
	tok, err := d.Token()
	if err != nil || tok == nil {
		return false
	}
	// An explicitly empty optional field must not disappear from the reviewed hash.
	switch key {
	case "audit", "capture":
		if tok != true {
			return false
		}
	case "method", "path", "session", "cookie", "mediaType", "baselineRun", "sha256", "ruleCase", "errorTestId":
		if tok == "" {
			return false
		}
	case "status":
		if tok == float64(0) {
			return false
		}
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			name, ok := k.(string)
			if err != nil || !ok || seen[name] {
				return false
			}
			switch name {
			case "schemaVersion", "planId", "target", "profile", "tasks", "id", "kind", "method", "path", "expect", "status", "timeoutMs", "dependsOn", "required", "ruleCase", "errorTestId", "choices", "label",
				"steps", "action", "testId", "value", "assets", "command", "entry", "sha256", "args", "body", "session", "cookie", "exitCode", "mediaType", "headers", "json", "name", "pointer", "equals", "audit", "capture", "visual", "mode", "baselineRun", "maxChangedPixels":
			default:
				return false
			}
			seen[name] = true
			if !validKeys(d, depth+1, name) {
				return false
			}
		}
	case json.Delim('['):
		for d.More() {
			if !validKeys(d, depth+1, "") {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

// schedule orders tasks after their prerequisites. If two checks each wait for the other, no
// order is possible and the plan is rejected.
// Pick the earliest ready task in file order. Inputs are bounded to maxTasks.
func schedule(tasks []Task) ([]string, error) {
	ids := map[string]bool{}
	for _, t := range tasks {
		if ids[t.ID] {
			return nil, errGraph
		}
		ids[t.ID] = true
	}
	for _, t := range tasks {
		seen := map[string]bool{}
		for _, dep := range t.DependsOn {
			if dep == t.ID || !ids[dep] || seen[dep] {
				return nil, errGraph
			}
			seen[dep] = true
		}
	}
	done := map[string]bool{}
	order := make([]string, 0, len(tasks))
	for len(order) < len(tasks) {
		before := len(order)
	next:
		for _, t := range tasks {
			if done[t.ID] {
				continue
			}
			for _, dep := range t.DependsOn {
				if !done[dep] {
					continue next
				}
			}
			done[t.ID] = true
			order = append(order, t.ID)
			break
		}
		if len(order) == before {
			return nil, errGraph
		}
	}
	return order, nil
}
