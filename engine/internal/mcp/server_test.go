package mcp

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

const initMessage = `{"jsonrpc":"2.0","id":"c1","method":"initialize","params":{"protocolVersion":"2025-06-18","clientInfo":{"name":"test","version":"1"},"capabilities":{}}}`
const initialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}`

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
	if !strings.Contains(responses[2], `"protocolVersion":"2025-06-18"`) || strings.Count(responses[3], `"inputSchema"`) != 9 || !strings.Contains(responses[4], "executionEnabled") {
		t.Fatal("negotiation or tools missing")
	}
	for _, args := range [][]string{nil, {"--root", t.TempDir(), "--allow-save"}, {"--root", t.TempDir(), "--approve", strings.Repeat("a", 64), "--target", "https://example.invalid"}} {
		if err := Serve(t.Context(), args, "dev", io.NopCloser(strings.NewReader("")), io.Discard); err != invalid {
			t.Error("invalid launch accepted")
		}
	}
	if err := Serve(t.Context(), []string{"--root", t.TempDir()}, "dev", io.NopCloser(strings.NewReader(strings.Repeat("X", 129<<10))), io.Discard); err != transport {
		t.Fatal("accepted oversized line")
	}
}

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

func waitJob(t *testing.T, j *job) {
	t.Helper()
	select {
	case <-j.done:
	case <-time.After(8 * time.Second):
		t.Fatal("worker leaked")
	}
}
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
