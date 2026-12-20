package plan

// A suite can combine startup, sign-in, API requests and browser visits. These rules enforce
// what may happen and in what order.

import (
	"errors"
	"flag"
	"image"
	"os"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/lifecycle"
)

// apiCall copies the approved request details into the API checker. For example, a named
// session travels with its own request.
func (t Task) apiCall() httpcheck.Call {
	return httpcheck.Call{ID: t.ID, Kind: t.Kind, Method: t.Method, Path: t.Path, Session: t.Session, Cookie: t.Cookie, Body: t.Body, Expect: t.Expect}
}

// validateSuite checks that the fields match the kind of task. A build command cannot be
// attached to a page visit.
func validateSuite(target string, t Task, journey bool) error {
	if !strings.HasPrefix(target, "http://") || !httpcheck.Allowed(target, "/") {
		return errors.New("TARGET_DENIED")
	}
	if t.Kind == "browser" && t.Steps != nil && len(t.Steps) == 0 {
		return errInvalid
	}
	if t.Kind != "browser" && (t.Steps != nil || t.Assets != nil) {
		return errInvalid
	}
	if t.Kind != "api" && t.Kind != "login" && t.Kind != "logout" && (t.Session != "" || t.Cookie != "" || t.Body != nil) {
		return errInvalid
	}
	if t.Kind == "build" || t.Kind == "start" {
		if !*t.Required || t.Command == nil || !t.Command.Valid() {
			return errInvalid
		}
	} else if t.Command != nil {
		return errInvalid
	}
	limit := maxTimeoutMS
	switch t.Kind {
	case "build":
		limit = 120000
		e := t.Expect
		if e.ExitCode == nil || *e.ExitCode != 0 || e.Status != 0 || t.Method != "" || t.Path != "" {
			return errInvalid
		}
		e.ExitCode = nil
		if !e.Plain() {
			return errInvalid
		}
	case "start":
		limit = 30000
		if t.Method != "GET" || !httpcheck.Allowed(target, t.Path) || t.Expect.Status != 200 || !t.Expect.Plain() {
			return errInvalid
		}
	case "browser":
		limit = 15000
		if t.Method != "GET" || t.Expect.Status != 200 || !t.Expect.Plain() {
			return errInvalid
		}
		if journey && !browser.ValidFormScope(target, t.Path, t.Assets, t.Steps) ||
			!journey && !browser.ValidScope(target, t.Path, t.Assets, t.Steps, t.Audit || t.Visual != nil) {
			return errInvalid
		}
	case "api", "login", "logout":
		if !t.apiCall().Valid(target) || t.Kind != "api" && !*t.Required {
			return errInvalid
		}
	default:
		return errInvalid
	}
	if t.TimeoutMS < 1 || t.TimeoutMS > limit {
		return errLimit
	}
	return nil
}

// validateOrder checks prerequisites across the suite. A request that needs a login must
// explicitly depend on it even if login appears earlier.
// Every selected retest must pull in the same lifecycle and login prerequisites.
// The file order alone is never permission to use a session.
func validateOrder(tasks []Task, order []string) error {
	single := map[string]string{}
	byID := map[string]Task{}
	browsers := 0
	for _, t := range tasks {
		byID[t.ID] = t
		switch t.Kind {
		case "browser":
			browsers++
			if browsers > 4 {
				return errLimit
			}
		case "build", "start", "login", "logout":
			if single[t.Kind] != "" {
				return errGraph
			}
			single[t.Kind] = t.ID
		}
	}
	ancestors := map[string]map[string]bool{}
	loggedOut := false
	for _, id := range order {
		t := byID[id]
		deps := map[string]bool{}
		for _, dep := range t.DependsOn {
			deps[dep] = true
			for ancestor := range ancestors[dep] {
				deps[ancestor] = true
			}
		}
		ancestors[id] = deps
		if build := single["build"]; build != "" && t.Kind != "build" && !deps[build] {
			return errGraph
		}
		if app := single["start"]; app != "" && t.Kind != "build" && t.Kind != "start" && !deps[app] {
			return errGraph
		}
		if t.Session != "" && (t.Session != single["login"] || !deps[t.Session] || loggedOut) {
			return errGraph
		}
		if t.Kind == "logout" {
			loggedOut = true
		}
	}
	return nil
}

// Permissions keeps each grant separate. Approving API writes, for example, cannot
// allow a form submission rehearsal.
type Permissions struct{ Build, Start, Auth, Write, Screenshots, Submit bool }

// Bind exposes these choices as explicit flags and keeps the trusted Node location under the
// operator's control.
func (p *Permissions) Bind(flags *flag.FlagSet, node *string) {
	flags.BoolVar(&p.Submit, "allow-submit", false, "approve the reviewed local submit events without sending a form")
	flags.BoolVar(&p.Screenshots, "allow-screenshots", false, "approve local PNG evidence for the reviewed browser steps")
	flags.BoolVar(&p.Build, "allow-build", false, "approve the reviewed build")
	flags.BoolVar(&p.Start, "allow-start", false, "approve local app startup and shutdown")
	flags.BoolVar(&p.Auth, "allow-auth", false, "approve login and logout with a synthetic account")
	flags.BoolVar(&p.Write, "allow-write", false, "approve non-GET API calls")
	flags.StringVar(node, "node", "", "absolute path to trusted Node executable")
}

// Allows checks each requested capability against the grants. A read-only session cannot run a
// write just because the plan mentions it.
func (p Permissions) Allows(request Permissions) bool {
	return (!request.Submit || p.Submit) && (!request.Screenshots || p.Screenshots) && (!request.Build || p.Build) && (!request.Start || p.Start) && (!request.Auth || p.Auth) && (!request.Write || p.Write)
}

// execution holds the resources prepared for a single run, including the local app and any
// approved reference images.
type execution struct {
	// replay pins the controls on the single visit allowed by a recording plan.
	replay        []browser.Gesture
	sampleBrowser browser.Sampler
	forms         map[string]browser.FormInventory
	suggest       bool
	journey       bool
	allowSubmit   bool
	baselines     map[string]*image.RGBA
	writer        *evidence.Writer
	app           *lifecycle.Runner
	session       *httpcheck.Session
	suite         bool
}

// prepare checks the entire selected set before execution. For example, asking for a form list
// without an audited browser step stops with FORM_AUDIT_REQUIRED.
func prepare(root *os.Root, req Request, tasks map[string]Task, order []string, doc Document) (execution, error) {
	var need Permissions
	hasAudit := false
	commands := map[string]lifecycle.Command{}
	for _, id := range order {
		t := tasks[id]
		if t.Command != nil {
			commands[id] = *t.Command
		}
		switch t.Kind {
		case "browser":
			hasAudit = hasAudit || t.Audit
			need.Submit = need.Submit || browser.Submits(t.Steps)
			need.Screenshots = need.Screenshots || t.Visual != nil
		case "build":
			need.Build = true
		case "start":
			need.Start = true
		case "login", "logout":
			need.Auth = true
		case "api":
			need.Write = need.Write || t.Method != "GET"
		}
	}
	if (req.Forms != nil || req.Suggest) && (!hasAudit || req.Forms == nil) {
		return execution{}, errors.New("FORM_AUDIT_REQUIRED")
	}
	if !req.Permissions.Allows(need) {
		return execution{}, errors.New("ACTION_APPROVAL_REQUIRED")
	}
	if need.Screenshots && !req.Save {
		return execution{}, errors.New("SCREENSHOT_SAVE_REQUIRED")
	}
	baselines := map[string]*image.RGBA{}
	for _, id := range order {
		spec := tasks[id].Visual
		if spec != nil && spec.Mode == "compare" {
			img, err := evidence.Baseline(root, doc.ID, id, req.Browser, *spec)
			if err != nil {
				return execution{}, err
			}
			baselines[id] = img
		}
	}
	session, err := httpcheck.NewSession(need.Auth)
	if err != nil {
		return execution{}, err
	}
	app, err := lifecycle.Prepare(root, req.Target, req.Node, commands)
	if err != nil {
		return execution{}, err
	}
	return execution{
		app: app, session: session, baselines: baselines, sampleBrowser: req.SampleBrowser, forms: req.Forms, suggest: req.Suggest,
		suite: doc.Suite(), journey: doc.formVisit(), allowSubmit: need.Submit,
	}, nil
}
