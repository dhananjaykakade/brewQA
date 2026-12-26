package security

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sample creates only invented input in a disposable directory, for example a
// minified browser file whose name and contents must never appear in a report.
func sample(t *testing.T, dir, name, text string) {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

// review checks the privacy and recovery instructions common to every report.
// For example, an unreadable file must still give the user a next step.
func review(t *testing.T, dir string, limit int, want Verdict, inputs ...Input) *Report {
	t.Helper()
	r, err := Inspect(t.Context(), dir, inputs, Expectations{Limit: limit})
	if err != nil || r == nil || r.Verdict != want || r.FilesRequested != len(inputs) || len(r.Checks) < len(inputs) {
		t.Fatalf("expected %s, got %+v, %v", want, r, err)
	}
	for _, c := range r.Checks {
		if c.File < 1 || c.File > len(inputs) || c.Area == "" || c.Evidence == "" ||
			c.Status != Checked && (c.Fix == "" || c.Verify == "" || c.Severity == "") {
			t.Fatalf("incomplete explanation: %+v", c)
		}
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{string(raw), r.Text()} {
		if strings.Contains(s, "private-input") || strings.Contains(s, dir) {
			t.Fatal("report leaked input")
		}
	}
	return r
}

// TestScope rejects an entire request before reading any files, even if the
// forbidden entry follows an otherwise valid source file.
func TestScope(t *testing.T) {
	dir := t.TempDir()
	first := Input{"source", "app.ts"}
	for _, in := range []Input{
		{"source", "../app.ts"}, {"source", "a/../app.ts"}, {"source", "/app.ts"},
		{"source", "*.ts"}, {"source", "a.ts:private.js"}, {"source", "C:/app.ts"},
		{"source", "a//b.js"}, {"source", ".env.ts"}, {"source", ".git/config.js"},
		{"source", "id_rsa/a.js"}, {"source", "cert.pem/a.js"}, {"source", "a./x.js"},
		{"source", ".brewqa/cache.ts"}, {"bundle", ".next/server/a.js"},
		{"bundle", "app.ts"}, {"bundle", "APP.TS"}, {"bundle", "APP.js.map"},
		{"manifest", "lock.json"}, {"controls", "package.json"}, {"audit", "app.md"},
		{"other", "input.js"}, {"source", strings.Repeat("a/", 33) + "a.ts"},
		{"source", strings.Repeat("a", 513) + ".ts"}, {"source", "APP.ts"},
	} {
		if r, err := Inspect(t.Context(), dir, []Input{first, in}, Expectations{}); err == nil || r != nil {
			t.Errorf("accepted %q", in)
		}
	}
	tooMany := make([]Input, maxFiles+1)
	for i := range tooMany {
		tooMany[i] = Input{"source", fmt.Sprintf("%d.js", i)}
	}
	for _, inputs := range [][]Input{nil, tooMany, {{"controls", "a.json"}, {"controls", "b.json"}}} {
		if r, err := Inspect(t.Context(), dir, inputs, Expectations{}); err == nil || r != nil {
			t.Fatal("invalid scope accepted")
		}
	}
	for _, root := range []string{"", "//private-input/share", filepath.Join(dir, "private-input")} {
		if r, err := Inspect(t.Context(), root, []Input{first}, Expectations{}); err == nil || r != nil || strings.Contains(err.Error(), "private-input") {
			t.Fatal("unsafe root handling")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if r, err := Inspect(ctx, dir, []Input{first}, Expectations{}); err == nil || err.Error() != "INSPECTION_INTERRUPTED" || r != nil {
		t.Fatal("ignored cancellation")
	}
}

// TestRedaction seeds all three warning families and verifies that repeated
// values yield one location per family, with no matching input in either format.
func TestRedaction(t *testing.T) {
	dir := t.TempDir()
	marker := "-----BEGIN " + "PRIVATE KEY-----"
	value := "ghp_" + strings.Repeat("z", 36)
	assignment := "api_key = " + "\"private-input-synthetic\""
	name := ".next/static/chunks/private-input.js"
	sample(t, dir, name, strings.Join([]string{"// demo", marker, value, assignment, assignment}, "\n"))
	sample(t, dir, "safe.ts", "const value = process.env.API_KEY")
	r := review(t, dir, 0, Review, Input{"bundle", name}, Input{"source", "safe.ts"})
	if len(r.Checks) != 4 || len(r.Unchecked) != 3 || r.Checks[3].Status != Checked ||
		r.Coverage != (Coverage{Total: 5, Evaluated: 2, WithWarnings: 1, NotRequested: 3}) {
		t.Fatal("incorrect coverage")
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for i, forbidden := range []string{marker, value, assignment} {
		c := r.Checks[i]
		if c.File != 1 || c.Area != "bundle" || c.Status != Review || c.Severity != "high" ||
			!strings.Contains(c.Evidence, fmt.Sprintf("line %d.", i+2)) ||
			strings.Contains(r.Text()+string(raw), forbidden) {
			t.Errorf("unsafe warning %d", i)
		}
	}
	sample(t, dir, name, "export const display = true")
	review(t, dir, 0, Checked, Input{"bundle", name})
	for _, prefix := range []string{"NEXT_PUBLIC_", "VITE_", "REACT_APP_", "PUBLIC_"} {
		sample(t, dir, name, prefix+assignment)
		review(t, dir, 0, Review, Input{"bundle", name})
	}
}

// TestReadLimits refuses binary, empty, oversized and missing inputs. A later
// missing file must not erase a warning from an earlier file (or vice versa).
func TestReadLimits(t *testing.T) {
	dir := t.TempDir()
	sample(t, dir, "risk.js", "access_token: "+"\"private-input-value\"")
	for i, body := range []string{"", " \n", "\xff", "a\x00b", strings.Repeat("x", maxBytes+1)} {
		name := fmt.Sprintf("%d.js", i)
		sample(t, dir, name, body)
		review(t, dir, 0, Incomplete, Input{"source", name})
	}
	risk, missing := Input{"source", "risk.js"}, Input{"bundle", "private-input.js"}
	for _, inputs := range [][]Input{{missing, risk}, {risk, missing}} {
		r := review(t, dir, 0, Incomplete, inputs...)
		if r.Checks[0].Status == r.Checks[1].Status {
			t.Fatal("mixed result lost")
		}
	}
	var inputs []Input
	for i := 0; i < 5; i++ {
		name := fmt.Sprintf("%d.js", i)
		sample(t, dir, name, strings.Repeat(" ", maxBytes-1)+"x")
		inputs = append(inputs, Input{"bundle", name})
	}
	r := review(t, dir, 0, Incomplete, inputs...)
	if r.Checks[3].Status != Checked || r.Checks[4].Status != Incomplete {
		t.Fatal("wrong aggregate read limit")
	}
}

// TestRefuseLinks checks both a file link and a linked folder, including a
// link whose destination is still inside the explicitly selected directory.
func TestRefuseLinks(t *testing.T) {
	dir := t.TempDir()
	sample(t, dir, "real/item.ts", "private-input")
	if err := os.Symlink(filepath.Join(dir, "real", "item.ts"), filepath.Join(dir, "alias.ts")); err != nil {
		t.Skipf("file symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	review(t, dir, 0, Incomplete, Input{"source", "alias.ts"})
	review(t, dir, 0, Incomplete, Input{"source", "alias/item.ts"})
}
