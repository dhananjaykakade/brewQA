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
	if good.Command != "security" || good.Security == nil || good.Security.Verdict != security.Checked || len(good.Security.Checks) != 4 ||
		good.Security.Coverage != (security.Coverage{Total: 5, Evaluated: 2, NotRequested: 3}) {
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

// TestSecurityCoverage exercises every selection of the five categories.
// For example, a manifest adds one evaluated category, while the invented
// advisory adds one and must also block release. No live project is needed.
func TestSecurityCoverage(t *testing.T) {
	options := [][]string{
		{"--source", "fixtures/security/observe.mjs"},
		{"--bundle", "fixtures/browser/clean/greeting.js"},
		{"--manifest", "package.json"},
		{"--audit", "fixtures/security/audit.json"},
		{"--controls", "fixtures/security/controls.json", "--limit", "2"},
	}
	// Each bit turns one option on or off, giving 32 combinations.
	for mask := range 1 << len(options) {
		args := []string{"--root", filepath.Join("..", "..", "..")}
		want := security.Coverage{Total: len(options)}
		securityExit, releaseExit := 0, 2
		for i, option := range options {
			if mask&(1<<i) == 0 {
				want.NotRequested++
				continue
			}
			args = append(args, option...)
			want.Evaluated++
			if option[0] == "--audit" {
				want.WithWarnings = 1
				securityExit, releaseExit = 3, 1
			}
		}
		r := invokeJSON(t, releaseExit, append([]string{"readiness"}, args...)...).Readiness
		if r == nil || r.SecurityCoverage != want || len(r.Blockers) != want.WithWarnings || !strings.Contains(r.Text(), want.Text()) {
			t.Fatal("unexpected release coverage or blocker count for", args)
		}
		// Only readiness offers an empty checklist. Security requires a file.
		if mask == 0 {
			if invokeJSON(t, 2, "security", "--root", args[1]).Error != "SECURITY_SCOPE_INVALID" {
				t.Fatal("accepted an empty security review")
			}
			continue
		}
		s := invokeJSON(t, securityExit, append([]string{"security"}, args...)...).Security
		if s == nil || s.Coverage != want || !strings.Contains(s.Text(), want.Text()) {
			t.Fatal("the two commands disagree for", args)
		}
	}
}

// TestSecurityPnpmExample runs the guide's invented example. All five categories
// are present, but the high rating still blocks a release on both platforms.
func TestSecurityPnpmExample(t *testing.T) {
	args := []string{"--root", filepath.Join("..", "..", ".."),
		"--source", "fixtures/security/observe.mjs", "--bundle", "fixtures/browser/clean/greeting.js",
		"--manifest", "package.json", "--audit", "fixtures/security/pnpm-summary.json",
		"--controls", "fixtures/security/admin-controls.json", "--access", "admin", "--limit", "2"}
	s := invokeJSON(t, 3, append([]string{"security"}, args...)...).Security
	r := invokeJSON(t, 1, append([]string{"readiness"}, args...)...).Readiness
	if s == nil || r == nil || s.Coverage != (security.Coverage{Total: 5, Evaluated: 5, WithWarnings: 1}) ||
		r.SecurityCoverage != s.Coverage || len(r.Blockers) != 1 || r.Blockers[0].Area != "audit" ||
		r.Blockers[0].Severity != "high" || !strings.Contains(r.Text(), "1 unrated") {
		t.Fatal("the pnpm example lost an advisory or a control")
	}
}

// TestSecurityAccess keeps the selected policy independent of the report.
// For example, an administrator passing a role check cannot establish ownership.
func TestSecurityAccess(t *testing.T) {
	dir := t.TempDir()
	const summary = `{"schemaVersion":1,"query":{"samples":2,"distinctInputs":2,"boundSamples":2,"distinctTemplates":1,"literalOccurrences":0},
		"authorization":{"admin":200,"member":403,"anonymous":401},"rateLimit":{"statuses":[200,200,429],"afterReset":200}}`
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "controls.json"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(summary)
	args := []string{"security", "--root", dir, "--controls", "controls.json", "--limit", "2"}
	admin := append(append([]string{}, args...), "--access", "admin")
	for _, cmd := range [][]string{args, append(args, "--access", "owner")} {
		got := invokeJSON(t, 2, cmd...).Security
		if got == nil || got.Coverage.Incomplete != 1 || !strings.Contains(got.Text(), "--access") {
			t.Fatal("the file changed the expected policy")
		}
	}
	good := invokeJSON(t, 0, admin...).Security
	if good == nil || good.Coverage.Evaluated != 1 || !strings.Contains(good.Text(), "Only the administrator") {
		t.Fatal("administrator comparison missing")
	}
	release := append([]string{"readiness"}, admin[1:]...)
	if r := invokeJSON(t, 2, release...).Readiness; r == nil || r.SecurityCoverage != good.Coverage {
		t.Fatal("inconsistent role selection")
	}
	write(strings.Replace(summary, `"member":403`, `"member":200`, 1))
	if s := invokeJSON(t, 3, admin...).Security; s == nil || s.Coverage.WithWarnings != 1 {
		t.Fatal("a member success should warn")
	}
	write(strings.Replace(summary, `"admin":200`, `"admin":403`, 1))
	if s := invokeJSON(t, 3, admin...).Security; s == nil || !strings.Contains(s.Text(), "administrator could not use") {
		t.Fatal("administrator lockout should be distinct from disclosure")
	}
	write(strings.Replace(summary, `"admin":200`, `"admin":503`, 1))
	if s := invokeJSON(t, 2, admin...).Security; s == nil || s.Coverage.Incomplete != 1 {
		t.Fatal("a server error cannot complete the check")
	}
	write(strings.Replace(summary, `"admin":200,"member":403`, `"admin":503,"member":200`, 1))
	r := invokeJSON(t, 1, release...).Readiness
	if r == nil || len(r.Blockers) != 1 || r.Blockers[0].Area != "authorization" || r.SecurityCoverage.Incomplete != 1 {
		t.Fatal("an incomplete comparison hid unexpected access")
	}
	write(strings.Replace(summary, `"admin":200,"member":403`, `"owner":200,"other":403`, 1))
	if s := invokeJSON(t, 2, admin...).Security; s == nil || s.Coverage.Incomplete != 1 {
		t.Fatal("owner evidence satisfied an administrator policy")
	}
	if s := invokeJSON(t, 0, append(args, "--access", "owner")...).Security; s == nil || s.Coverage.Evaluated != 1 {
		t.Fatal("explicit owner selection failed")
	}
	if r := invokeJSON(t, 2, "readiness", "--root", dir, "--access", "admin"); r.Error == "" || r.Readiness != nil {
		t.Fatal("policy requires a controls file")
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
		{"--root", dir, "--source", "app.js", "--access", "admin"},
		{"--root", dir, "--controls", "a.json", "--access", "private-input"},
		{"--root", dir, "--controls", "a.json", "--access", "owner", "--access", "admin"},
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
