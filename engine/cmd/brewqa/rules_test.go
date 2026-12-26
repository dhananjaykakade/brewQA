package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// ruleExample is the same reviewed booking example used by the contracts package.
const ruleExample = "packages/contracts/examples/americano-rules.v1.6.json"

// TestRuleApprovalBeforeVisit ensures a relabelled test cannot reuse permission,
// even if the page and all the steps are identical.
func TestRuleApprovalBeforeVisit(t *testing.T) {
	target, visits := tastingServer(t, nil)
	args := reviewedBrowserArgs(t, target, "chrome", fixtureFile(t, ruleExample))
	preview := invokeJSON(t, 0, append([]string{"plan"}, args[:4]...)...)
	if !strings.Contains(preview.text(), "odd-group | invalid case | Expected Between allowed values") {
		t.Fatal(preview.text())
	}
	doc := preview.Review.Plan
	doc.Tasks[0].RuleCase = "boundary"
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(args[1], args[3]), data, 0600); err != nil {
		t.Fatal(err)
	}
	if out := invokeJSON(t, 2, append([]string{"test"}, args...)...); out.Error != "APPROVAL_MISMATCH" || visits.Load() != 0 {
		t.Fatal("reused permission for an edited example", out)
	}
}

// TestLiveRuleExamples proves that the two limits work, the odd group fails
// for the right reason and a regular group produces the right booking summary.
// A selected retest must visit the page again and leave the first report alone.
func TestLiveRuleExamples(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to check the booking examples")
	}
	target, visits := tastingServer(t, fixtureFile(t, "fixtures/browser/tasting.html"))
	args := reviewedBrowserArgs(t, target, name, fixtureFile(t, ruleExample))
	out := invokeJSON(t, 0, append([]string{"test", "--save"}, args...)...)
	if visits.Load() != 4 || len(out.Report.Results) != 4 || !strings.Contains(out.text(), "Observed Text matched") {
		t.Fatal(out.text())
	}
	for i, expected := range []string{"approvedText", "stepMismatch", "valid", "valid"} {
		r := out.Report.Results[i].Rule
		if r == nil || r.Expected != expected || r.Observed != expected {
			t.Fatal(i, r)
		}
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, args[1], out.Report.RunID, file)
		if bytes.Contains(data, []byte("4 guests, pickup")) || bytes.Contains(data, []byte("testId")) {
			t.Fatal("unexpected page content or selector in", file)
		}
		if file == "report.html" && !bytes.Contains(data, []byte("Between allowed values")) {
			t.Fatal("missing plain-language result")
		}
	}
	retry := invokeJSON(t, 0, append([]string{"retest", "--run", out.Report.RunID, "--only", "odd-group", "--save"}, args...)...)
	if visits.Load() != 5 || len(retry.Report.Results) != 1 || retry.Report.RunID == out.Report.RunID ||
		retry.Report.Results[0].Rule.Observed != "stepMismatch" {
		t.Fatal(retry.text())
	}
	full := invokeJSON(t, 2, "readiness", "--root", args[1], "--plan", args[3], "--run", out.Report.RunID).Readiness
	part := invokeJSON(t, 2, "readiness", "--root", args[1], "--plan", args[3], "--run", retry.Report.RunID).Readiness
	if len(full.Checked) != 4 || len(full.Missing) != 8 || len(part.Checked) != 1 || part.Missing[0].Area != "Partial retest" || visits.Load() != 5 {
		t.Fatal("rule coverage or offline retest scope changed")
	}
}

// TestLiveRuleDifferences gives the runner a wrong price, a wrong error reason
// and a missing setup field. A blocked fourth case must stay unchecked too.
func TestLiveRuleDifferences(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to check deliberately wrong expectations")
	}
	target, visits := tastingServer(t, fixtureFile(t, "fixtures/browser/tasting.html"))
	var doc plan.Document
	if err := json.Unmarshal(fixtureFile(t, ruleExample), &doc); err != nil {
		t.Fatal(err)
	}
	*doc.Tasks[0].Steps[3].Value = "private-wrong-cost"
	*doc.Tasks[1].Steps[1].Value = "rangeOverflow"
	doc.Tasks[2].Steps[0].TestID = "missing"
	doc.Tasks[3].DependsOn = []string{"minimum-group"}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	args := reviewedBrowserArgs(t, target, name, data)
	out := invokeJSON(t, 1, append([]string{"test", "--save"}, args...)...)
	if visits.Load() != 3 || out.Report.Verdict != "NOT READY" || len(out.Report.Results) != 4 ||
		!strings.Contains(out.text(), "Expected Above the maximum | Observed Between allowed values") {
		t.Fatal(out.text())
	}
	for i, want := range []struct{ code, observed string }{
		{"TEXT_MISMATCH", "differentText"}, {"VALIDITY_MISMATCH", "stepMismatch"},
		{"ELEMENT_MISSING", "notChecked"}, {"PREREQUISITE_FAILED", "notChecked"},
	} {
		got := out.Report.Results[i]
		if got.Code != want.code || got.Rule == nil || got.Rule.Observed != want.observed {
			t.Fatalf("example %d: %s", i, out.text())
		}
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, args[1], out.Report.RunID, file)
		if bytes.Contains(data, []byte("private-wrong-cost")) || bytes.Contains(data, []byte("4 guests, pickup")) {
			t.Fatal("comparison exposed text in", file)
		}
	}
}

// TestLiveRuleSignals distinguishes an app's validation error from a native
// range limit. A wrong amount in a text box must be reported without its value.
func TestLiveRuleSignals(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test field signals")
	}
	target, _ := tastingServer(t, []byte(`<!doctype html>
	<label>Group<input type="number" min="2" max="6" step="2" value="7" data-testid="guests"></label>
	<label>Name<input aria-invalid="true" data-testid="name"></label>
	<label>Total<input data-testid="total" value="private-amount"></label>`))
	var doc plan.Document
	if err := json.Unmarshal(fixtureFile(t, ruleExample), &doc); err != nil {
		t.Fatal(err)
	}
	for i, example := range []struct{ action, id, value string }{
		{"expectValue", "total", "private-amount"}, {"expectValidity", "name", "invalid"},
		{"expectValidity", "guests", "stepMismatch"}, {"expectValue", "total", "wrong-amount"},
	} {
		doc.Tasks[i].Steps = []browser.Step{{Action: example.action, TestID: example.id, Value: &example.value}}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	args := reviewedBrowserArgs(t, target, name, data)
	out := invokeJSON(t, 1, append([]string{"test", "--save"}, args...)...)
	for i, want := range []string{"approvedValue", "ariaInvalid", "stepMismatch", "differentValue"} {
		if r := out.Report.Results[i].Rule; r == nil || r.Observed != want || r.Matches() != (i < 3) {
			t.Fatal(out.text())
		}
	}
	if out.Report.Results[3].Code != "INPUT_MISMATCH" || strings.Contains(out.text(), "-amount") {
		t.Fatal(out.text())
	}
}
