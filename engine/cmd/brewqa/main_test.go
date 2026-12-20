package main

// Run small commands inside a test so their messages and exit codes can be checked together.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// invokeJSON asks for a machine-readable answer and checks its version, exit code and privacy.
// A private test string in the reply fails the test.
func invokeJSON(t *testing.T, want int, args ...string) output {
	t.Helper()
	var out, stderr bytes.Buffer
	status := run(t.Context(), append(args, "--json"), &out, &stderr)
	if status != want || stderr.Len() != 0 || strings.Contains(out.String(), "private-input") {
		t.Fatalf("status %d stdout %q stderr %q", status, out.String(), stderr.String())
	}
	var decoded output
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil || decoded.Version != version {
		t.Fatalf("bad JSON %q: %v", out.String(), err)
	}
	return decoded
}

// TestLocalInspection checks how an empty folder differs from a project with a package file.
// The names of scripts can appear, their contents stay private.
func TestLocalInspection(t *testing.T) {
	dir := t.TempDir()
	if r := invokeJSON(t, 0, "doctor", "--root", dir); r.Capabilities == nil || r.Capabilities.OS == "" {
		t.Errorf("%+v", r)
	}
	if r := invokeJSON(t, 2, "discover", "--root", dir); r.Error != "MANIFEST_MISSING" {
		t.Errorf("%+v", r)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"scripts":{"build":"private-input"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if r := invokeJSON(t, 0, "discover", "--root", dir); r.Project == nil || r.Project.Framework != "Node.js" || len(r.Project.Scripts) != 1 {
		t.Errorf("%+v", r)
	}
	if r := invokeJSON(t, 2, "doctor", "--root", filepath.Join(dir, "private-input")); r.Error != "ROOT_UNAVAILABLE" {
		t.Errorf("%+v", r)
	}
}

// TestStatusExitCodes shows that a 404 is a success when the test expected 404. An invalid
// address is a separate kind of error.
func TestStatusExitCodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Private", "private-input")
		http.Error(w, "private-input", 404)
	}))
	defer srv.Close()
	if r := invokeJSON(t, 0, "espresso", "--target", srv.URL, "--expect", "404"); r.Result == nil || r.Result.Outcome != "PASS" {
		t.Fatal(r)
	}
	if r := invokeJSON(t, 1, "espresso", "--target", srv.URL); r.Result == nil || r.Result.Outcome != "FAIL" || r.Result.Actual != 404 {
		t.Fatal(r)
	}
	if r := invokeJSON(t, 2, "espresso", "--target", srv.URL+"?private-input"); r.Result == nil || r.Result.Outcome != "BLOCKED" {
		t.Fatal(r)
	}
	if r := invokeJSON(t, 2, "espresso", "--expect", "private-input"); r.Error != "INVALID_ARGUMENTS" {
		t.Fatal(r)
	}
	if r := invokeJSON(t, 2, "private-input"); r.Error != "UNKNOWN_COMMAND" {
		t.Fatal(r)
	}
}

// TestTextOutput checks the human-readable messages. For example, requesting help should show
// how to run the environment check.
func TestTextOutput(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
		code int
	}{
		{nil, "brewqa doctor", 0}, {[]string{"--version"}, "brewqa " + version, 0},
		{[]string{"doctor", "--root", t.TempDir()}, "Project directory opened", 0},
		{[]string{"espresso"}, "TARGET_DENIED", 2}, {[]string{"private-input"}, "UNKNOWN_COMMAND", 2},
	} {
		var buf bytes.Buffer
		if status := run(t.Context(), tc.args, &buf, &buf); status != tc.code || !strings.Contains(buf.String(), tc.want) || strings.Contains(buf.String(), "private-input") {
			t.Errorf("status %d output %q", status, buf.String())
		}
	}
}
