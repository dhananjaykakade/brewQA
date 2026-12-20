package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// TestSecurityCommand exercises the documented example. A matching summary
// exits 0, a warning exits 3 and incomplete evidence takes priority with 2.
func TestSecurityCommand(t *testing.T) {
	root := filepath.Join("..", "..", "..", "fixtures", "security")
	args := []string{"security", "--root", root, "--controls", "controls.json", "--limit", "2", "--source", "observe.mjs"}
	good := invokeJSON(t, 0, args...)
	if good.Command != "security" || good.Security == nil || good.Security.Verdict != security.Checked || len(good.Security.Checks) != 4 {
		t.Fatal("missing isolated results")
	}
	args = append(args, "--audit", "audit.json")
	warning := invokeJSON(t, 3, args...)
	if warning.Security == nil || warning.Security.Verdict != security.Review || len(warning.Security.Checks) != 5 || warning.Security.Checks[4].File != 3 {
		t.Fatal("missing advisory")
	}
	both := invokeJSON(t, 2, append(args, "--bundle", "private-input.js")...)
	if both.Security == nil || both.Security.Verdict != security.Incomplete || both.Security.Checks[4].Status != security.Review {
		t.Fatal("partial result dropped a warning")
	}
}

// TestSecurityPrivateOutput checks both output formats and the contents of
// the selected folder. No source execution, result file or implicit scan is needed.
func TestSecurityPrivateOutput(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "private-input.js")
	body := []byte("throw new Error('private-input')\nconst password = " + "\"private-input-secret\"")
	if err := os.WriteFile(file, body, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"security", "--root", dir, "--source", filepath.Base(file)}
	warning := invokeJSON(t, 3, args...)
	var stdout, stderr bytes.Buffer
	if code := run(t.Context(), args, &stdout, &stderr); code != 3 || stderr.Len() != 0 ||
		stdout.String() != warning.Security.Text()+"\n" || strings.Contains(stdout.String(), "private-input") {
		t.Fatal("unexpected text or private content")
	}
	for _, fragment := range []string{"File 1", "line 2", "high", "Next step", "Verify", "Not requested"} {
		if !strings.Contains(stdout.String(), fragment) {
			t.Errorf("missing %q", fragment)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatal("unexpected writes")
	}
	if actual, err := os.ReadFile(file); err != nil || !bytes.Equal(body, actual) {
		t.Fatal("changed input")
	}
}

// TestSecurityArgumentErrors ensures that neither a typo nor a second scope
// flag can silently redirect the review or print a private argument.
func TestSecurityArgumentErrors(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"--source", "app.ts"}, {"--root", dir}, {"--root", dir, "--root", "private-input", "--source", "app.ts"},
		{"--root", "", "--bundle", "file.js"}, {"--root", dir, "--bundle", "../private-input.js"},
		{"--root", dir, "--controls", "a.json", "--limit", "0"}, {"--root", dir, "--controls", "a.json", "--limit", "101"},
		{"--root", dir, "--controls", "a.json", "--limit", "1", "--limit", "2"},
		{"--root", dir, "--source", "app.js", "--limit", "1"}, {"--root", dir, "--audit", "report.json", "private-input"},
		{"--root", dir, "--target", "private-input"}, {"--root", dir, "--save", "private-input"},
		{"--root", dir, "--source", "app.ts", "--private-input"}, {"--root", dir, "--audit"},
	} {
		args = append([]string{"security"}, args...)
		r := invokeJSON(t, 2, args...)
		if r.Error == "" || r.Security != nil {
			t.Fatal("accepted malformed review")
		}
		var stdout, stderr bytes.Buffer
		if run(t.Context(), args, &stdout, &stderr) != 2 || stdout.Len() != 0 || strings.Contains(stderr.String(), "private-input") {
			t.Fatal("invalid scope leaked the arguments")
		}
	}
}
