package mcp

// These tools let an assistant propose checks, request an already approved run and follow its
// progress. A job ID is a receipt for that conversation.
// See https://modelcontextprotocol.io/specification/2025-06-18

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"sync/atomic"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/discovery"
	"github.com/dhananjaykakade/brewQA/engine/internal/doctor"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// tool describes one named operation and the information it accepts. For example, a status
// request needs a job ID.
type tool struct {
	name, help         string
	required, optional []string
}

var (
	// runFields lists the basic details needed to request an approved plan.
	runFields = []string{"file", "target", "approve", "profile"}
	// executionOptions lists extra choices, such as saving results, that need permission.
	executionOptions = []string{"save", "browser", "build", "start", "auth", "write", "screenshots", "submit"}
	// jobField identifies a session job when requesting progress or cancellation.
	jobField = []string{"jobId"}
	// idPattern recognizes a saved run or job by its 32 hexadecimal characters.
	idPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// taskPattern limits retest selections to short task names.
	taskPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	// tools describes the operations available to the connected assistant.
	tools = []tool{
		{"brewqa_doctor", "Inspect local capabilities and whether this session permits execution.", nil, nil},
		{"brewqa_discover", "List untested route candidates, packages and coverage gaps in the pinned root.", nil, nil},
		{"brewqa_draft", "Turn the user’s goal into proposed checks for exact static pages from brewqa_discover. Supply grounded expected statuses, test IDs and assertions. Propose audit or capture only when requested. Returns a validated plan without file writes, network or execution.", []string{"target", "checks"}, []string{"package"}},
		{"brewqa_plan", "Preview a relative plan file offline. Review every literal with the operator. A digest cannot grant permission.", []string{"file"}, nil},
		{"brewqa_run", "Start a preapproved local check. Returns a jobId. Poll status, then read the report. Save only with separate permission.", runFields, executionOptions},
		{"brewqa_retest", "Start a targeted retest from a saved runId. Keep the original assertions, dependencies and browser.", slices.Concat(runFields, []string{"runId", "only"}), executionOptions},
		{"brewqa_status", "Get a session job state and count of completed checks.", jobField, nil},
		{"brewqa_cancel", "Cancel the active job and release its browser and any app it started. Poll status to confirm shutdown.", jobField, nil},
		{"brewqa_report", "Read a completed session job's redacted report, including its runId if saved.", jobField, nil},
		{"brewqa_failures", "Read failed, blocked and incomplete checks for a completed session job.", jobField, nil},
	}
)

// proposalSchema describes which details belong in a suggested page check, such as the path and
// expected response status.
func proposalSchema() object {
	path := object{"type": "string", "minLength": 1, "maxLength": 2048}
	step := object{"type": "object", "additionalProperties": false, "required": []string{"action", "testId"}, "properties": object{
		"action": object{"type": "string", "enum": []string{"click", "fill", "follow", "select", "expectText", "expectValue", "expectVisible", "expectChecked", "expectHidden", "expectRequired", "expectValidity", "toggle", "submit"}},
		"testId": object{"type": "string", "pattern": taskPattern.String()}, "value": path,
	}}
	page := object{"type": "object", "additionalProperties": false, "required": []string{"path", "status"}, "properties": object{
		"path": path, "status": object{"type": "integer", "minimum": 200, "maximum": 599, "description": "Expected non-redirect response. Browser checks require 200."},
		"steps":  object{"type": "array", "minItems": 1, "maxItems": 12, "items": step, "description": "End with an assertion. Use synthetic literals only. Form actions require audit on every task. Submit rehearses only the local event and needs separate approval."},
		"assets": object{"type": "array", "minItems": 1, "maxItems": 16, "items": path},
		"audit":  object{"type": "boolean", "const": true}, "capture": object{"type": "boolean", "const": true},
		"ruleCase":    object{"type": "string", "enum": []string{"valid", "invalid", "boundary"}, "description": "Use the owner's examples only. Label and audit every task. End with expectValidity, expectText or expectValue. For example, test the minimum group size."},
		"errorTestId": object{"type": "string", "pattern": taskPattern.String(), "description": "For workflows, name the owner's error marker on every audited task, such as order-error. Start and end with expectText. Keep ruleCase and screenshots separate."},
	}}
	return object{"type": "array", "minItems": 1, "maxItems": 16, "items": page}
}

// catalog builds the tool list shown to a connected assistant, including which inputs are
// required.
func catalog() []object {
	list := make([]object, 0, len(tools))
	for _, t := range tools {
		props := object{}
		for _, key := range slices.Concat(t.required, t.optional) {
			var schema object
			switch key {
			case "package":
				schema = object{"type": "string", "minLength": 1, "maxLength": 512, "description": "Exact package directory returned by discovery"}
			case "checks":
				schema = proposalSchema()
			case "file":
				schema = object{"type": "string", "description": "Plan JSON path relative to the pinned workspace", "maxLength": 512, "minLength": 1}
			case "target":
				schema = object{"type": "string", "description": "Exact approved loopback HTTP origin", "maxLength": 64}
			case "approve":
				schema = object{"type": "string", "pattern": hashPattern.String(), "description": "SHA-256 reviewed and pinned by the operator"}
			case "build", "start", "auth", "write", "screenshots":
				schema = object{"type": "boolean", "description": "Opt in to a separately granted " + key + " action."}
			case "submit":
				schema = object{"type": "boolean", "description": "Request an explicitly granted local submit event on the approved form. No form data is sent."}
			case "save":
				schema = object{"type": "boolean", "description": "Opt in to local reports. Defaults to false."}
			case "profile":
				schema = object{"type": "string", "enum": []string{"espresso", "americano"}}
			case "browser":
				schema = object{"type": "string", "enum": []string{"chrome", "chromium", "edge"}}
			case "only":
				schema = object{"type": "array", "items": object{"type": "string", "pattern": taskPattern.String()}, "minItems": 1, "maxItems": 16, "uniqueItems": true}
			case "jobId", "runId":
				schema = object{"type": "string", "pattern": idPattern.String()}
			}
			props[key] = schema
		}
		input := object{"type": "object", "properties": props, "additionalProperties": false}
		if len(t.required) > 0 {
			input["required"] = t.required
		}
		list = append(list, object{"name": t.name, "description": t.help, "inputSchema": input})
	}
	return list
}

// request collects the validated details for one call. A saved run ID identifies earlier
// evidence while a job ID identifies current work.
type request struct {
	plan.Request
	jobID     string
	member    string
	proposals []plan.Proposal
}

// arguments checks the submitted fields against the selected tool. An unexpected or incorrectly
// typed field invalidates the request.
func arguments(name string, values fields) (request, bool) {
	var req request
	idx := slices.IndexFunc(tools, func(t tool) bool { return t.name == name })
	if idx < 0 {
		return req, false
	}
	t := tools[idx]
	for _, key := range t.required {
		if _, ok := values[key]; !ok {
			return req, false
		}
	}
	for k, v := range values {
		if !slices.Contains(t.required, k) && !slices.Contains(t.optional, k) {
			return req, false
		}
		x := str(v)
		switch k {
		case "checks":
			var ok bool
			req.proposals, ok = plan.Proposals(v)
			if !ok {
				return req, false
			}
		case "package":
			if x == "" || len(x) > 512 {
				return req, false
			}
			req.member = x
		case "file":
			if x == "" || len(x) > 512 {
				return req, false
			}
			req.File = x
		case "target":
			if x == "" || len(x) > 64 {
				return req, false
			}
			req.Target = x
		case "approve":
			if !hashPattern.MatchString(x) {
				return req, false
			}
			req.Approved = x
		case "save", "build", "start", "auth", "write", "screenshots", "submit":
			if string(v) != "false" && string(v) != "true" {
				return req, false
			}
			dest := map[string]*bool{"save": &req.Save, "build": &req.Build, "start": &req.Start, "auth": &req.Auth, "write": &req.Write, "screenshots": &req.Screenshots, "submit": &req.Submit}
			*dest[k] = string(v) == "true"
		case "profile":
			if x != "espresso" && x != "americano" {
				return req, false
			}
			req.Profile = x
		case "browser":
			if x != "chrome" && x != "edge" && x != "chromium" {
				return req, false
			}
			req.Browser = x
		case "jobId", "runId":
			if !idPattern.MatchString(x) {
				return req, false
			}
			if k == "jobId" {
				req.jobID = x
			} else {
				req.RetestOf = x
			}
		case "only":
			if json.Unmarshal(v, &req.Only) != nil || len(req.Only) < 1 || len(req.Only) > 16 {
				return req, false
			}
			for i, id := range req.Only {
				if !taskPattern.MatchString(id) || slices.Contains(req.Only[:i], id) {
					return req, false
				}
			}
		default:
			return req, false
		}
	}
	return req, true
}

// call matches each request to the permissions set by the person who opened the session. A
// different target blocks execution.
func (s *server) call(ctx context.Context, name string, r request) (any, error) {
	switch name {
	case "brewqa_doctor":
		return object{"capabilities": doctor.Check(), "executionEnabled": s.approved != "", "saveEnabled": s.allowSave, "browserGrant": s.browser, "buildEnabled": s.grants.Build, "startEnabled": s.grants.Start, "authEnabled": s.grants.Auth, "writeEnabled": s.grants.Write, "screenshotsEnabled": s.grants.Screenshots, "submitEnabled": s.grants.Submit}, nil
	case "brewqa_discover":
		limited, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return discovery.Inspect(limited, s.root)
	case "brewqa_draft":
		limited, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return plan.Draft(limited, s.root, plan.DraftOptions{Target: r.Target, Package: r.member, Checks: r.proposals})
	case "brewqa_plan":
		return plan.LoadRoot(s.root, r.File)
	case "brewqa_run", "brewqa_retest":
		if s.approved == "" {
			return nil, errors.New("OPERATOR_APPROVAL_REQUIRED")
		}
		if r.Target != s.target || r.Approved != s.approved || r.Browser != s.browser || r.Save && !s.allowSave || !s.grants.Allows(r.Permissions) {
			return nil, errors.New("SESSION_SCOPE_DENIED")
		}
		r.Node = s.node
		r.Version = s.version
		return s.start(ctx, r.Request)
	}
	for _, j := range s.jobs {
		if j.id == r.jobID {
			return j.query(name)
		}
	}
	return nil, errors.New("JOB_UNKNOWN")
}

// job tracks one run while the assistant continues to ask questions. Progress is a count until
// the final report is ready.
// A single worker may run at once. The event loop owns the job list.
// The worker publishes the final immutable report by closing done.
type job struct {
	id        string
	cancel    context.CancelFunc
	done      chan struct{}
	completed atomic.Int32
	report    evidence.Report
	err       error
}

// finished checks for the completion signal without making a status request wait for a slow
// test.
func (j *job) finished() bool {
	select {
	case <-j.done:
		return true
	default:
		return false
	}
}

// start assigns an ID and starts one worker. A second run is refused while that worker is still
// active.
func (s *server) start(parent context.Context, r plan.Request) (object, error) {
	if n := len(s.jobs); n > 0 && !s.jobs[n-1].finished() {
		return nil, errors.New("RUN_BUSY")
	}
	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, errors.New("JOB_ID_UNAVAILABLE")
	}
	ctx, cancel := context.WithCancel(parent)
	j := &job{id: hex.EncodeToString(key[:]), cancel: cancel, done: make(chan struct{})}
	if len(s.jobs) == 8 {
		s.jobs = s.jobs[1:]
	}
	s.jobs = append(s.jobs, j)
	go func() {
		defer close(j.done)
		defer cancel()
		j.report, j.err = plan.RunRoot(ctx, s.root, r, func(evidence.TaskResult) { j.completed.Add(1) })
	}()
	return object{"jobId": j.id, "state": "started"}, nil
}

// stop cancels outstanding work and waits for cleanup before the connection releases the
// project folder.
func (s *server) stop() {
	for _, j := range s.jobs {
		j.cancel()
		<-j.done
	}
}

// query returns progress or the finished report. Asking only for issues leaves out passed
// checks and keeps blocked ones.
func (j *job) query(name string) (any, error) {
	if !j.finished() {
		if name == "brewqa_cancel" {
			j.cancel()
			return object{"state": "cancelling"}, nil
		}
		if name == "brewqa_status" {
			return object{"state": "running", "completed": j.completed.Load()}, nil
		}
		return nil, errors.New("RUN_PENDING")
	}
	if j.err != nil {
		return nil, j.err
	}
	switch name {
	case "brewqa_report":
		return j.report, nil
	case "brewqa_failures":
		issues := []evidence.TaskResult{}
		for _, row := range j.report.Results {
			if row.Outcome != "PASS" {
				issues = append(issues, row)
			}
		}
		return object{"verdict": j.report.Verdict, "issues": issues}, nil
	default:
		return object{"state": "finished", "completed": j.completed.Load(), "verdict": j.report.Verdict, "runId": j.report.RunID}, nil
	}
}
