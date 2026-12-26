package mcp

// These tests imitate the messages a desktop assistant sends. A temporary local server counts
// which requests actually reach it.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// initMessage opens the conversation with a proposed protocol version and request ID.
const initMessage = `{"jsonrpc":"2.0","id":"c1","method":"initialize","params":{"protocolVersion":"2025-06-18","clientInfo":{"name":"test","version":"1"},"capabilities":{}}}`

// initialized signals that the client is ready to use tools after the initial reply.
const initialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}`

// TestTransport checks the handshake, available tools and errors for malformed messages. A
// notification should produce no extra reply.
func TestTransport(t *testing.T) {
	const list = `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	const call = `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"brewqa_doctor","arguments":{}}}`
	lines := []string{list, "untrusted", initMessage, initialized, list, call, strings.Replace(call, "arguments\":{}", "arguments\":{\"root\":\"private-input\"}", 1), strings.Replace(call, "brewqa_doctor", "shell", 1), strings.Replace(call, `"name":`, `"name":"a","name":`, 1), `{"jsonrpc":"2.0","id":5,"method":"ping"}`}
	var buf bytes.Buffer
	if err := Serve(t.Context(), []string{"--root", t.TempDir()}, "dev", io.NopCloser(strings.NewReader(strings.Join(lines, "\n"))), &buf); err != nil {
		t.Fatal(err)
	}
	responses := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(responses) != 9 || strings.Contains(buf.String(), "private-input") {
		t.Fatal("non-protocol output", buf.String())
	}
	for i, want := range []int{-32002, -32700, 0, 0, 0, -32602, -32602, -32600, 0} {
		var resp struct {
			JSONRPC string
			Error   struct{ Code int }
		}
		if err := json.Unmarshal([]byte(responses[i]), &resp); err != nil || resp.JSONRPC != "2.0" || resp.Error.Code != want {
			t.Error(responses[i])
		}
	}
	if !strings.Contains(responses[2], `"protocolVersion":"2025-06-18"`) || strings.Count(responses[3], `"inputSchema"`) != 10 || !strings.Contains(responses[4], "executionEnabled") {
		t.Fatal("negotiation or tools missing")
	}
	for _, args := range [][]string{nil, {"--root", t.TempDir(), "--allow-save"}, {"--root", t.TempDir(), "--allow-auth"}, {"--root", t.TempDir(), "--allow-build", "--approve", strings.Repeat("b", 64), "--target", "http://localhost:4174"}, {"--root", t.TempDir(), "--approve", strings.Repeat("a", 64), "--target", "https://example.invalid"}} {
		if err := Serve(t.Context(), args, "dev", io.NopCloser(strings.NewReader("")), io.Discard); err != invalid {
			t.Error("invalid launch accepted")
		}
	}
	if err := Serve(t.Context(), []string{"--root", t.TempDir()}, "dev", io.NopCloser(strings.NewReader(strings.Repeat("X", 129<<10))), io.Discard); err != transport {
		t.Fatal("accepted oversized line")
	}
}

// TestToolValidation tries missing or unexpected tool arguments and verifies they cannot start
// a check.
func TestToolValidation(t *testing.T) {
	for _, raw := range []string{
		`{"file":"a","target":"x","approve":"bad","profile":"espresso"}`,
		`{"file":"a","target":"x","approve":"HASH","profile":"espresso","Save":true}`,
		`{"file":"a","target":"x","approve":"HASH","profile":"espresso","save":"false"}`,
		`{"file":"a","target":"x","approve":"HASH","profile":"espresso","browser":"path"}`,
	} {
		var args fields
		if err := json.Unmarshal([]byte(strings.ReplaceAll(raw, "HASH", strings.Repeat("1", 64))), &args); err != nil {
			t.Fatal(err)
		}
		if _, ok := arguments("brewqa_run", args); ok {
			t.Fatal(raw)
		}
	}
}

// TestWorkflowDraft lets a person review the heading and failure panel together.
// Even a matching fingerprint on a draft cannot open the page.
func TestWorkflowDraft(t *testing.T) {
	s, scope := session(t, func(http.ResponseWriter, *http.Request) {
		t.Error("draft contacted the app")
	})
	if err := s.root.WriteFile("package.json", []byte(`{"dependencies":{"vite":"1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.root.WriteFile("index.html", []byte("<title>Menu</title>"), 0600); err != nil {
		t.Fatal(err)
	}
	target, err := json.Marshal(scope.Target)
	if err != nil {
		t.Fatal(err)
	}
	const check = `[{"path":"/","status":200,"audit":true,"errorTestId":"offline","steps":[{"action":"expectText","testId":"title","value":"Menu"}]}]`
	values := fields{"target": target, "checks": json.RawMessage(check)}
	req, ok := arguments("brewqa_draft", values)
	if !ok {
		t.Fatal("workflow rejected")
	}
	result, err := s.call(t.Context(), "brewqa_draft", req)
	draft, typed := result.(plan.Review)
	if err != nil || !typed || draft.Plan.SchemaVersion != "1.7" || draft.Plan.Tasks[0].ErrorTestID != "offline" {
		t.Fatal("lost workflow", err)
	}
	req.Approved = draft.Hash
	if _, err := s.call(t.Context(), "brewqa_run", req); err == nil || err.Error() != "OPERATOR_APPROVAL_REQUIRED" {
		t.Fatal("draft became a grant", err)
	}
}

// TestRuleDraft lets an assistant propose the minimum group size without
// contacting the page. It cannot turn that suggestion into an approved run.
func TestRuleDraft(t *testing.T) {
	s, scope := session(t, func(http.ResponseWriter, *http.Request) {
		t.Error("draft contacted the app")
	})
	if err := s.root.WriteFile("package.json", []byte(`{"dependencies":{"vite":"1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.root.WriteFile("index.html", []byte("<title>Practice</title>"), 0600); err != nil {
		t.Fatal(err)
	}
	target, err := json.Marshal(scope.Target)
	if err != nil {
		t.Fatal(err)
	}
	const check = `[{"path":"/","status":200,"audit":true,"ruleCase":"boundary","steps":[{"action":"fill","testId":"guests","value":"2"},{"action":"expectValidity","testId":"guests","value":"valid"}]}]`
	values := fields{"target": target, "checks": json.RawMessage(check)}
	req, ok := arguments("brewqa_draft", values)
	if !ok {
		t.Fatal("rule example rejected")
	}
	result, err := s.call(t.Context(), "brewqa_draft", req)
	draft, typed := result.(plan.Review)
	if err != nil || !typed || draft.Plan.SchemaVersion != "1.6" || draft.Plan.Tasks[0].RuleCase != "boundary" {
		t.Fatal("lost rule example", err)
	}
	req.Approved = draft.Hash
	if _, err := s.call(t.Context(), "brewqa_run", req); err == nil || err.Error() != "OPERATOR_APPROVAL_REQUIRED" {
		t.Fatal("draft became a grant", err)
	}
	for _, bad := range []string{strings.Replace(check, "boundary", "invalid", 1), strings.Replace(check, `"audit":true,`, "", 1)} {
		values["checks"] = json.RawMessage(bad)
		if candidate, ok := arguments("brewqa_draft", values); ok {
			if _, err := s.call(t.Context(), "brewqa_draft", candidate); err == nil {
				t.Fatal("invalid draft accepted")
			}
		}
	}
}

// session prepares one approved local plan and test server so each test can vary just one
// permission or result.
func session(t *testing.T, handler http.HandlerFunc) (*server, request) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{root: root, version: "test"}
	t.Cleanup(func() {
		s.stop()
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	raw := `{"schemaVersion":"1.0","planId":"check","target":"` + srv.URL + `","profile":"espresso","tasks":[{"id":"homepage","method":"GET","kind":"http","path":"/","expect":{"status":200},"timeoutMs":5000,"required":true,"dependsOn":[]}]}`
	if err := root.WriteFile("plan.json", []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	req := request{Request: plan.Request{File: "plan.json", Target: srv.URL, Profile: "espresso", Save: true}}
	info, err := s.call(t.Context(), "brewqa_plan", req)
	if err != nil {
		t.Fatal(err)
	}
	req.Approved = info.(plan.Review).Hash
	return s, req
}

// waitJob gives a job a fixed time to finish. A stuck worker makes the test fail on timeout.
func waitJob(t *testing.T, j *job) {
	t.Helper()
	select {
	case <-j.done:
	case <-time.After(8 * time.Second):
		t.Fatal("worker leaked")
	}
}

// TestOperatorScopeAndRetest checks that a retest stays within the approved plan and cannot
// replace its target or fingerprint.
func TestOperatorScopeAndRetest(t *testing.T) {
	var hits atomic.Int32
	s, req := session(t, func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			http.Error(w, "private-input", 500)
			return
		}
		w.WriteHeader(200)
	})
	for _, test := range []struct {
		grant, target string
		save          bool
	}{
		{"", "", false}, {req.Approved, req.Target, false}, {strings.Repeat("1", 64), req.Target, true}, {req.Approved, req.Target + "/", true},
	} {
		s.approved, s.target, s.allowSave = test.grant, test.target, test.save
		if _, err := s.call(t.Context(), "brewqa_run", req); err == nil {
			t.Fatal("self-authorized execution")
		}
	}
	if hits.Load() != 0 || len(s.jobs) > 0 {
		t.Fatal("denied run reached network")
	}
	if _, err := s.root.Lstat(".brewqa"); !os.IsNotExist(err) {
		t.Fatal("unexpected evidence")
	}
	s.approved, s.target, s.allowSave = req.Approved, req.Target, true
	if _, err := s.call(t.Context(), "brewqa_run", req); err != nil {
		t.Fatal(err)
	}
	j := s.jobs[0]
	waitJob(t, j)
	if j.err != nil || j.report.Verdict != plan.NotReady || j.report.RunID == "" {
		t.Fatal(j.report, j.err)
	}
	issues, err := s.call(t.Context(), "brewqa_failures", request{jobID: j.id})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(issues)
	if err != nil || !bytes.Contains(data, []byte("STATUS_MISMATCH")) || bytes.Contains(data, []byte("private-input")) {
		t.Fatal(string(data))
	}
	req.Only, req.RetestOf = []string{"homepage"}, j.report.RunID
	if _, err := s.call(t.Context(), "brewqa_retest", req); err != nil {
		t.Fatal(err)
	}
	next := s.jobs[1]
	waitJob(t, next)
	if next.err != nil || next.report.Verdict != plan.Passed || next.report.RetestOf != j.report.RunID {
		t.Fatal(next.report, next.err)
	}
	if err := s.root.WriteFile("plan.json", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.call(t.Context(), "brewqa_retest", req); err != nil {
		t.Fatal(err)
	}
	waitJob(t, s.jobs[2])
	if s.jobs[2].err == nil || hits.Load() != 2 {
		t.Fatal("changed plan executed")
	}
}

// TestBusyCancelAndDisconnect starts a slow request, tries a competing run and checks cleanup
// on both cancellation and disconnection.
func TestBusyCancelAndDisconnect(t *testing.T) {
	for _, disconnect := range []bool{true, false} {
		started := make(chan struct{})
		s, req := session(t, func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() })
		s.approved, s.target, req.Save = req.Approved, req.Target, false
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if _, err := s.call(ctx, "brewqa_run", req); err != nil {
			t.Fatal(err)
		}
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("not started")
		}
		if _, err := s.call(ctx, "brewqa_run", req); err == nil {
			t.Fatal("concurrent run")
		}
		j := s.jobs[0]
		if disconnect {
			s.stop()
		} else if _, err := s.call(ctx, "brewqa_cancel", request{jobID: j.id}); err != nil {
			t.Fatal(err)
		}
		waitJob(t, j)
		if j.err != nil || j.report.Verdict != plan.Incomplete || j.report.Results[0].Code != "CANCELLED" {
			t.Fatal(j.report, j.err)
		}
	}
}

// TestAppActionGrants exercises individual permissions for actions such as starting an app. A
// request cannot grant itself a missing permission.
func TestAppActionGrants(t *testing.T) {
	var calls atomic.Int32
	s, req := session(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Error("unexpected request")
		}
		calls.Add(1)
		w.WriteHeader(204)
	})
	req.Profile = "americano"
	req.Save = false
	raw := `{"schemaVersion":"1.3","planId":"cleanup","target":"` + req.Target + `","profile":"americano","tasks":[{"id":"remove","method":"DELETE","kind":"api","path":"/fixture","expect":{"status":204},"timeoutMs":5000,"required":true,"dependsOn":[]}]}`
	if err := s.root.WriteFile(req.File, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	preview, err := s.call(t.Context(), "brewqa_plan", req)
	if err != nil {
		t.Fatal(err)
	}
	s.approved, s.target = preview.(plan.Review).Hash, req.Target
	fields := fields{"file": json.RawMessage(`"plan.json"`), "profile": json.RawMessage(`"americano"`), "approve": json.RawMessage(`"` + s.approved + `"`), "target": json.RawMessage(`"` + s.target + `"`)}
	for _, key := range []string{"node", "password", "write", "auth", "build", "start"} {
		fields[key] = json.RawMessage(`"true"`)
		if _, ok := arguments("brewqa_run", fields); ok {
			t.Fatal("unsafe input", key)
		}
		fields[key] = json.RawMessage("true")
		if key != "node" && key != "password" {
			r, ok := arguments("brewqa_run", fields)
			if !ok {
				t.Fatal(key)
			}
			if _, err := s.call(t.Context(), "brewqa_run", r); err == nil || err.Error() != "SESSION_SCOPE_DENIED" {
				t.Fatal(key, err)
			}
		}
		delete(fields, key)
	}
	s.grants.Write = true
	for _, allowed := range []bool{false, true} {
		if allowed {
			fields["write"] = json.RawMessage("true")
		}
		request, ok := arguments("brewqa_run", fields)
		if !ok {
			t.Fatal("invalid call")
		}
		if _, err := s.call(t.Context(), "brewqa_run", request); err != nil {
			t.Fatal(err)
		}
		job := s.jobs[len(s.jobs)-1]
		waitJob(t, job)
		if !allowed {
			if job.err == nil || job.err.Error() != "ACTION_APPROVAL_REQUIRED" || calls.Load() != 0 {
				t.Fatal(job.err)
			}
		} else if job.err != nil || calls.Load() != 1 || job.report.Verdict != plan.Passed {
			t.Fatal(job.err, job.report)
		}
	}
}

// TestSubmitGrant requires a selected browser, an operator grant and a separate request.
// For example, permission to write through an API cannot enable a local form rehearsal.
func TestSubmitGrant(t *testing.T) {
	hash := strings.Repeat("b", 64)
	args := []string{"--root", t.TempDir(), "--target", "http://localhost:4173", "--approve", hash, "--allow-submit"}
	if err := Serve(t.Context(), args, "dev", io.NopCloser(strings.NewReader("")), io.Discard); err != invalid {
		t.Fatal("accepted without a browser", err)
	}
	if err := Serve(t.Context(), append(args, "--browser", "chrome"), "dev", io.NopCloser(strings.NewReader("")), io.Discard); err != nil {
		t.Fatal(err)
	}
	values := fields{"file": json.RawMessage(`"test.json"`), "profile": json.RawMessage(`"americano"`), "target": json.RawMessage(`"http://localhost:4173"`), "approve": json.RawMessage(`"` + hash + `"`), "browser": json.RawMessage(`"chrome"`)}
	r, ok := arguments("brewqa_run", values)
	if !ok || r.Submit {
		t.Fatal("submit must be opt-in")
	}
	values["submit"] = json.RawMessage(`"yes"`)
	if _, ok := arguments("brewqa_run", values); ok {
		t.Fatal("string permission accepted")
	}
	values["submit"] = json.RawMessage("true")
	r, ok = arguments("brewqa_run", values)
	if !ok || !r.Submit {
		t.Fatal("missing tool opt-in")
	}
	s := server{approved: hash, target: r.Target, browser: r.Browser, grants: plan.Permissions{Write: true}}
	if _, err := s.call(t.Context(), "brewqa_run", r); err == nil || err.Error() != "SESSION_SCOPE_DENIED" {
		t.Fatal(err)
	}
	s.grants.Submit = true
	if !s.grants.Allows(r.Permissions) {
		t.Fatal("matching grant denied")
	}
}

// TestAssistantPromptAndScreenPermissions checks the planning prompt and verifies that
// screenshot access depends on the operator's startup choices.
func TestAssistantPromptAndScreenPermissions(t *testing.T) {
	for _, test := range []struct {
		args string
		ok   bool
	}{
		{`{"target":"http://localhost:4173","goal":"Verify the menu"}`, true},
		{`{"target":"http://other.invalid:4173","goal":"Verify the menu"}`, false},
		{`{"target":"http://localhost:4173","goal":""}`, false},
		{`{"target":"http://localhost:4173","goal":"Verify","save":true}`, false},
	} {
		if _, ok := planningPrompt(fields{"name": json.RawMessage(`"brewqa_generate_plan"`), "arguments": json.RawMessage(test.args)}); ok != test.ok {
			t.Fatal(test.args)
		}
	}
	args := []string{"--root", t.TempDir(), "--target", "http://localhost:4173", "--approve", strings.Repeat("a", 64), "--allow-screenshots"}
	for _, extra := range [][]string{nil, {"--allow-save"}, {"--browser", "chrome"}} {
		if err := Serve(t.Context(), append(args, extra...), "dev", io.NopCloser(strings.NewReader("")), io.Discard); err != invalid {
			t.Fatal("partial screenshot grant accepted", err)
		}
	}
	values := fields{"file": json.RawMessage(`"test.json"`), "profile": json.RawMessage(`"americano"`), "target": json.RawMessage(`"http://localhost:4173"`), "approve": json.RawMessage(`"` + strings.Repeat("a", 64) + `"`), "screenshots": json.RawMessage("true"), "save": json.RawMessage("true"), "browser": json.RawMessage(`"chrome"`)}
	r, ok := arguments("brewqa_run", values)
	if !ok || !r.Screenshots || !r.Save {
		t.Fatal("missing tool opt-in")
	}
	s := server{approved: r.Approved, target: r.Target, browser: r.Browser, allowSave: true}
	if _, err := s.call(t.Context(), "brewqa_run", r); err == nil || err.Error() != "SESSION_SCOPE_DENIED" {
		t.Fatal(err)
	}
}
