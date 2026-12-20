package main

// Keep permission to read a plan separate from permission to visit the pages in it.

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// TestPlanCLI checks that preview sends no requests and execution returns the reviewed results.
// The user can inspect the checklist first.
func TestPlanCLI(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Error(w, "private-input", 404)
	}))
	defer srv.Close()
	dir := t.TempDir()
	for _, tc := range []struct {
		status   int
		required bool
		code     int
		verdict  string
	}{
		{404, true, 0, "PASSED CHECKED SCOPE"}, {200, true, 1, "NOT READY"}, {200, false, 3, "REVIEW"},
	} {
		body := fmt.Sprintf(`{"schemaVersion":"1.0","planId":"cli","target":%q,"profile":"espresso","tasks":[{"id":"home","kind":"http","method":"GET","path":"/","expect":{"status":%d},"timeoutMs":5000,"dependsOn":[],"required":%t}]}`, srv.URL, tc.status, tc.required)
		if err := os.WriteFile(filepath.Join(dir, "plan.json"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		before := calls.Load()
		review := invokeJSON(t, 0, "plan", "--root", dir, "--plan", "plan.json").Review
		if review == nil || calls.Load() != before {
			t.Fatal("review made a request or did not return a plan")
		}
		args := []string{"test", "--root", dir, "--plan", "plan.json", "--profile", "espresso", "--target", srv.URL, "--approve", review.Hash}
		got := invokeJSON(t, tc.code, args...)
		if got.Report == nil || got.Report.Verdict != tc.verdict || got.Report.Hash != review.Hash || calls.Load() != before+1 {
			t.Fatalf("%+v", got)
		}
		if text := got.text(); !strings.Contains(text, "received 404") || strings.Contains(text, srv.URL) || strings.Contains(text, "private-input") {
			t.Fatalf("bad report: %s", text)
		}
	}
	var buf bytes.Buffer
	if code := run(t.Context(), []string{"plan", "--root", dir, "--plan", "plan.json"}, &buf, &buf); code != 0 || !strings.Contains(buf.String(), "Preview only") || !strings.Contains(buf.String(), "required=false") {
		t.Fatal(buf.String())
	}
}

// TestPlanRejectsImplicitScope rejects a missing or ambiguous scope. A convenient default must
// never pick a project or target on the operator’s behalf.
func TestPlanRejectsImplicitScope(t *testing.T) {
	for _, args := range [][]string{
		{"plan", "--plan", "plan.json"},
		{"plan", "--root", "."},
		{"test", "--root", ".", "--plan", "plan.json"},
		{"test", "--root", ".", "--plan", "plan.json", "--profile", "other"},
		{"test", "--root", ".", "--plan", "plan.json", "--approve", "private-input", "--target", "http://localhost:3000", "--expect", "200"},
		{"plan", "--root", ".", "--plan", "../private-input.json"},
	} {
		got := invokeJSON(t, 2, args...)
		if got.Error == "" || got.Report != nil || got.Review != nil {
			t.Fatalf("%+v", got)
		}
	}
}
