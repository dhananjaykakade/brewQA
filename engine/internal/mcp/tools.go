package mcp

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

type tool struct {
	name, help         string
	required, optional []string
}

var (
	runFields        = []string{"file", "target", "approve", "profile"}
	executionOptions = []string{"save", "browser", "build", "start", "auth", "write", "screenshots"}
	jobField         = []string{"jobId"}
	idPattern        = regexp.MustCompile(`^[0-9a-f]{32}$`)
	taskPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	tools            = []tool{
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

func proposalSchema() object {
	path := object{"type": "string", "minLength": 1, "maxLength": 2048}
	step := object{"type": "object", "additionalProperties": false, "required": []string{"action", "testId"}, "properties": object{
		"action": object{"type": "string", "enum": []string{"click", "fill", "follow", "select", "expectText", "expectValue", "expectVisible", "expectChecked"}},
		"testId": object{"type": "string", "pattern": taskPattern.String()}, "value": path,
	}}
	page := object{"type": "object", "additionalProperties": false, "required": []string{"path", "status"}, "properties": object{
		"path": path, "status": object{"type": "integer", "minimum": 200, "maximum": 599, "description": "Expected non-redirect response. Browser checks require 200."},
		"steps":  object{"type": "array", "minItems": 1, "maxItems": 12, "items": step, "description": "End with an assertion. Use synthetic literals only."},
		"assets": object{"type": "array", "minItems": 1, "maxItems": 16, "items": path},
		"audit":  object{"type": "boolean", "const": true}, "capture": object{"type": "boolean", "const": true},
	}}
	return object{"type": "array", "minItems": 1, "maxItems": 16, "items": page}
}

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

type request struct {
	plan.Request
	jobID     string
	member    string
	proposals []plan.Proposal
}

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
		case "save", "build", "start", "auth", "write", "screenshots":
			if string(v) != "false" && string(v) != "true" {
				return req, false
			}
			dest := map[string]*bool{"save": &req.Save, "build": &req.Build, "start": &req.Start, "auth": &req.Auth, "write": &req.Write, "screenshots": &req.Screenshots}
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

func (s *server) call(ctx context.Context, name string, r request) (any, error) {
	switch name {
	case "brewqa_doctor":
		return object{"capabilities": doctor.Check(), "executionEnabled": s.approved != "", "saveEnabled": s.allowSave, "browserGrant": s.browser, "buildEnabled": s.grants.Build, "startEnabled": s.grants.Start, "authEnabled": s.grants.Auth, "writeEnabled": s.grants.Write, "screenshotsEnabled": s.grants.Screenshots}, nil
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

func (j *job) finished() bool {
	select {
	case <-j.done:
		return true
	default:
		return false
	}
}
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
func (s *server) stop() {
	for _, j := range s.jobs {
		j.cancel()
		<-j.done
	}
}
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
