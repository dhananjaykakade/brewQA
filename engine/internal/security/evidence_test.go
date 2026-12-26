package security

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture reads a committed synthetic example. The Node test independently
// reproduces controls.json using the in-memory SQLite example.
func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "fixtures", "security", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestCoverage counts each category once. For example, two source
// files and one browser asset cover two of the five evidence categories.
func TestCoverage(t *testing.T) {
	dir := t.TempDir()
	sample(t, dir, "page.ts", "export const title = 'Welcome'")
	sample(t, dir, "form.tsx", "export const fields = []")
	sample(t, dir, "app.js", "const total = 36")
	sample(t, dir, "package.json", `{"dependencies":{}}`)
	sample(t, dir, "controls.json", fixture(t, "controls.json"))
	sample(t, dir, "audit.json", fixture(t, "audit.json"))
	files := []Input{{"source", "page.ts"}, {"source", "form.tsx"}, {"bundle", "app.js"}, {"manifest", "package.json"}}
	r := review(t, dir, 0, Checked, files...)
	if r.Coverage != (Coverage{Total: 5, Evaluated: 3, NotRequested: 2}) ||
		!strings.Contains(r.Text(), "3 of 5 security evidence categories | 2 missing or incomplete") || strings.Join(r.Unchecked, ",") != "audit,controls" ||
		!strings.Contains(r.Text(), "--audit") || !strings.Contains(r.Text(), "--controls") || strings.Contains(r.Text(), "--source") {
		t.Fatal("source, bundle and manifest should leave two inputs open", r.Coverage)
	}

	// Three control comparisons count once. A known advisory needs review
	// even when all five categories have enough data to evaluate.
	files = append(files, Input{"controls", "controls.json"}, Input{"audit", "audit.json"})
	r = review(t, dir, 2, Review, files...)
	if r.Coverage != (Coverage{Total: 5, Evaluated: 5, WithWarnings: 1}) || !strings.Contains(r.Text(), "0 missing or incomplete | 1 with warnings") {
		t.Fatal("a completed comparison hid its warning", r.Coverage)
	}

	// Omitting the allowance leaves controls incomplete. An unreadable
	// source keeps that entire category open despite a readable first file.
	r = review(t, dir, 0, Incomplete, append(files, Input{"source", "missing.ts"})...)
	if r.Coverage != (Coverage{Total: 5, Evaluated: 3, Incomplete: 2, WithWarnings: 1}) {
		t.Fatal("partial evidence counted as evaluated", r.Coverage)
	}
}

// TestInventory counts declarations without exposing a package registry,
// package name or version. An invalid later section must stop a clean result.
func TestInventory(t *testing.T) {
	dir := t.TempDir()
	in := Input{"manifest", "package.json"}
	sample(t, dir, in.Path, `{
        "dependencies":{"private-input":"file:private-input"},
        "devDependencies":{"a":"1","b":"2"},
        "optionalDependencies":{"a":"3"},
        "peerDependencies":{},
        "scripts":{"install":"private-input"}
    }`)
	r := review(t, dir, 0, Checked, in)
	if !strings.Contains(r.Text(), "1 regular, 2 development, 1 optional, 0 peer") ||
		!strings.Contains(r.Text(), "audit") {
		t.Fatal("inventory or unchecked audit missing")
	}
	for _, invalid := range []string{
		`{}`, `{"dependencies":null}`, `{"dependencies":{}}{}`,
		`{"dependencies":{},"dependencies":{}}`, `{"dependencies":{"": "1"}}`,
		`{"dependencies":{},"peerDependencies":{"x":null}}`,
		`{"devDependencies":[],"dependencies":{}}`, `{"dependencies":{"x": " "}}`,
		`{"dependencies":{},"extra":` + strings.Repeat("[", 33) + "0" + strings.Repeat("]", 33) + "}",
	} {
		sample(t, dir, in.Path, invalid)
		review(t, dir, 0, Incomplete, in)
	}
}

// TestAudit refuses inconsistent, unsupported or ambiguous summaries. A clean
// report requires an explicit zero in every category and an empty package map.
func TestAudit(t *testing.T) {
	dir := t.TempDir()
	in := Input{"audit", "private-input.json"}
	sample(t, dir, in.Path, fixture(t, "audit.json"))
	r := review(t, dir, 0, Review, in)
	if r.Checks[0].Severity != "high" || strings.Contains(r.Text(), "synthetic-example") {
		t.Fatal("unsafe advisory")
	}
	const clean = `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"info":0,"low":0,"moderate":0,"high":0,"critical":0,"total":0}}}`
	sample(t, dir, in.Path, clean)
	review(t, dir, 0, Checked, in)
	const affected = `{"auditReportVersion":2,"vulnerabilities":{"private-input":{"severity":"moderate","url":"private-input"},"b":{"severity":"critical"}},"metadata":{"vulnerabilities":{"info":0,"low":0,"moderate":1,"high":0,"critical":1,"total":2}}}`
	sample(t, dir, in.Path, affected)
	if got := review(t, dir, 0, Review, in).Checks[0].Severity; got != "critical" {
		t.Fatal(got)
	}
	for _, tc := range [][2]string{
		{`"critical":1`, `"critical":0`}, {`"total":2`, `"total":1`},
		{`"high":0`, `"high":null`}, {`"info":0`, `"info":-1`},
		{`"low":0`, `"low":"0"`}, {`"moderate":1`, `"moderate":1,"moder\u0061te":1`},
		{`"moderate"`, `"urgent"`}, {`"severity"`, `"Severity"`},
		{`"auditReportVersion":2`, `"auditReportVersion":1`},
		{`"metadata"`, `"error":"private-input","metadata"`},
	} {
		sample(t, dir, in.Path, strings.Replace(affected, tc[0], tc[1], 1))
		review(t, dir, 0, Incomplete, in)
	}
}

// TestPnpmSummary rejects contradictory or mixed formats. For example, an
// advisory without a score needs review even when it is the only finding.
func TestPnpmSummary(t *testing.T) {
	dir := t.TempDir()
	in := Input{"audit", "private-input.json"}
	const clean = `{"pnpmAuditVersion":1,"packages":4,"affected":0,"ratings":[]}`
	sample(t, dir, in.Path, clean)
	if r := review(t, dir, 0, Checked, in); !strings.Contains(r.Text(), "0 of 4 locked versions") {
		t.Fatal("missing inventory size")
	}
	const affected = `{"pnpmAuditVersion":1,"packages":4,"affected":3,"ratings":["critical","unrated","moderate"]}`
	sample(t, dir, in.Path, affected)
	if r := review(t, dir, 0, Review, in); r.Checks[0].Severity != "critical" || !strings.Contains(r.Text(), "1 unrated") {
		t.Fatal("highest severity or unrated count was lost")
	}
	sample(t, dir, in.Path, `{"pnpmAuditVersion":1,"packages":1,"affected":1,"ratings":["unrated"]}`)
	if got := review(t, dir, 0, Review, in).Checks[0].Severity; got != "unknown" {
		t.Fatal("a missing score became a clean result")
	}
	for _, bad := range []string{
		strings.Replace(clean, `"packages":4`, `"packages":0`, 1),
		strings.Replace(clean, `"ratings":[]`, `"ratings":null`, 1),
		strings.Replace(clean, `"ratings":[]`, `"auditReportVersion":2`, 1),
		strings.Replace(affected, `"critical"`, `"private-input"`, 1),
		strings.Replace(affected, `"affected":3`, `"affected":2`, 1),
		strings.Replace(affected, `"packages":4`, `"packages":1`, 1),
		strings.Replace(affected, `"pnpmAuditVersion":1`, `"pnpmAuditVersion":2`, 1),
		strings.Replace(affected, `"ratings"`, `"ratings":[],"ratings"`, 1),
		strings.Replace(affected, `"packages"`, `"error":"private-input","packages"`, 1),
	} {
		sample(t, dir, in.Path, bad)
		review(t, dir, 0, Incomplete, in)
	}
}

// TestPartialAccess keeps unexpected success visible even if a different
// identity had a server error. The review must describe both facts.
func TestPartialAccess(t *testing.T) {
	dir := t.TempDir()
	in := Input{"controls", "observations.json"}
	sample(t, dir, in.Path, `{"schemaVersion":1,"authorization":{"owner":503,"other":200,"anonymous":401}}`)
	r := review(t, dir, 2, Incomplete, in)
	var missing, warning bool
	for _, c := range r.Checks {
		if c.Area == "authorization" {
			missing = missing || c.Status == Incomplete
			warning = warning || (c.Status == Review && c.Severity == "high")
		}
	}
	if !missing || !warning || r.Coverage != (Coverage{Total: 5, Incomplete: 1, NotRequested: 4, WithWarnings: 1}) {
		t.Fatal("partial access evidence hid an outcome")
	}
}

// TestIsolatedControls changes one observation at a time. A failed comparison
// calls for review, whereas missing evidence and server failures stay unknown.
func TestIsolatedControls(t *testing.T) {
	dir := t.TempDir()
	in := Input{"controls", "observations.json"}
	const q = `"query":{"samples":2,"distinctInputs":2,"boundSamples":2,"distinctTemplates":1,"literalOccurrences":0}`
	const a = `"authorization":{"owner":200,"other":403,"anonymous":401}`
	const l = `"rateLimit":{"statuses":[200,200,429],"afterReset":200}`
	const clean = `{"schemaVersion":1,` + q + "," + a + "," + l + "}"
	sample(t, dir, in.Path, fixture(t, "controls.json"))
	r := review(t, dir, 2, Checked, in)
	if len(r.Checks) != 3 {
		t.Fatal("expected three separate controls")
	}
	review(t, dir, 0, Incomplete, in)
	review(t, dir, 3, Incomplete, in)
	for _, tc := range []struct {
		from, to, area string
		want           Verdict
	}{
		{`"boundSamples":2`, `"boundSamples":1`, "query", Review},
		{`"distinctTemplates":1`, `"distinctTemplates":2`, "query", Review},
		{`"literalOccurrences":0`, `"literalOccurrences":1`, "query", Review},
		{`"distinctInputs":2`, `"distinctInputs":1`, "query", Incomplete},
		{`"boundSamples":2`, `"boundSamples":3`, "query", Incomplete},
		{`"samples":2`, `"samples":null`, "query", Incomplete},
		{`"samples":2`, `"samples":2,"raw":"private-input"`, "query", Incomplete},
		{q + ",", "", "query", Incomplete},
		{`"other":403`, `"other":200`, "authorization", Review},
		{`"anonymous":401`, `"anonymous":200`, "authorization", Review},
		{`"owner":200`, `"owner":403`, "authorization", Review},
		{`"other":403`, `"other":401`, "authorization", Review},
		{`"owner":200`, `"owner":503`, "authorization", Incomplete},
		{`"other":403`, `"other":302`, "authorization", Incomplete},
		{`"other":403`, `"other":404`, "authorization", Checked},
		{a + ",", "", "authorization", Incomplete},
		{"200,200,429", "200,200,200", "rateLimit", Review},
		{"200,200,429", "200,429,429", "rateLimit", Review},
		{`"afterReset":200`, `"afterReset":429`, "rateLimit", Review},
		{`"afterReset":200`, `"afterReset":503`, "rateLimit", Incomplete},
		{"200,200,429", "200,200,500", "rateLimit", Incomplete},
		{"200,200,429", "200,200,null", "rateLimit", Incomplete},
		{"200,200,429", "200,429", "rateLimit", Incomplete},
		{"," + l, "", "rateLimit", Incomplete},
		{`"schemaVersion":1`, `"schemaVersion":2`, "controls", Incomplete},
		{`"schemaVersion":1`, `"schemaVersion":1,"limit":3`, "controls", Incomplete},
		{`"owner":200`, `"owner":403,"owner":200`, "controls", Incomplete},
	} {
		data := strings.Replace(clean, tc.from, tc.to, 1)
		if data == clean {
			t.Fatal("unused case", tc)
		}
		sample(t, dir, in.Path, data)
		r := review(t, dir, 2, tc.want, in)
		found := false
		for _, c := range r.Checks {
			if c.Area == tc.area && c.Status == tc.want {
				found = true
				if tc.to == `"owner":403` && (c.Severity != "moderate" || !strings.Contains(c.Evidence, "owner could not open")) {
					t.Fatal("owner locked out should be distinct from disclosure")
				}
				if tc.to == `"other":200` && (c.Severity != "high" || !strings.Contains(c.Evidence, "besides the owner")) {
					t.Fatal("unexpected access needs an explanation")
				}
			} else if c.Status != Checked {
				t.Fatal("unrelated result", tc)
			}
		}
		if !found || tc.area != "controls" && len(r.Checks) != 3 {
			t.Fatalf("wrong control: %+v", tc)
		}
	}
}
