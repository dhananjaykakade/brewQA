package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// workflowExample is the same coffee order a user can preview from the guide.
const workflowExample = "packages/contracts/examples/americano-workflow.v1.7.json"

// TestWorkflowApproval checks the marker before launch. A reviewer who chose
// order-error has not authorized a different panel or a submit rehearsal.
func TestWorkflowApproval(t *testing.T) {
	target, visits := tastingServer(t, nil)
	args := reviewedBrowserArgs(t, target, "chrome", fixtureFile(t, workflowExample))
	preview := invokeJSON(t, 0, append([]string{"plan"}, args[:4]...)...)
	if !strings.Contains(preview.text(), `Check visible text at steps [1 3 5 7] | Stop if "order-error" appears`) {
		t.Fatal(preview.text())
	}
	doc := preview.Review.Plan
	doc.Tasks[0].ErrorTestID = "other"
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(args[1], args[3]), data, 0600); err != nil {
		t.Fatal(err)
	}
	if out := invokeJSON(t, 2, append([]string{"test"}, args...)...); out.Error != "APPROVAL_MISMATCH" || visits.Load() != 0 {
		t.Fatal("reused approval for a changed marker", out)
	}
	doc.Tasks[0].Steps[5].Action = "submit"
	data, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	args = reviewedBrowserArgs(t, target, "chrome", data)
	if out := invokeJSON(t, 2, append([]string{"test"}, args...)...); out.Error != "ACTION_APPROVAL_REQUIRED" || visits.Load() != 0 {
		t.Fatal("missing submission grant", out)
	}
}

// TestLiveWorkflowRetest checks a quiet HTTP 200 failure. The drink summary
// still matches when the store displays an error. Only a fresh visit to the
// fixed store should confirm the fourth result.
func TestLiveWorkflowRetest(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to verify the rendered coffee order")
	}
	menu := fixtureFile(t, "fixtures/browser/menu.html")
	options := fixtureFile(t, "fixtures/browser/options.html")
	soldOut := bytes.Replace(options, []byte(`data-sold-out="false"`), []byte(`data-sold-out="true"`), 1)
	var fixed atomic.Bool
	var visits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits.Add(1)
		var page []byte
		switch r.URL.RequestURI() {
		case "/menu":
			page = menu
		case "/options":
			page = soldOut
			if fixed.Load() {
				page = options
			}
		default:
			t.Error("unexpected request")
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write(page); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	args := reviewedBrowserArgs(t, srv.URL, name, fixtureFile(t, workflowExample))
	out := invokeJSON(t, 1, append([]string{"test", "--save", "--forms"}, args...)...)
	row := out.Report.Results[0]
	if visits.Load() != 2 || out.Report.Verdict != plan.NotReady || row.Actual != 200 ||
		row.Code != "SCREEN_ERROR" || row.FailedStep != 7 || row.Workflow == nil ||
		!slices.Equal(row.Workflow.Checkpoints, []int{1, 3, 5, 7}) || row.Workflow.Matched != 3 ||
		!strings.Contains(out.text(), "Visible results confirmed 3 of 4") {
		t.Fatal(out.text())
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, args[1], out.Report.RunID, file)
		for _, private := range []string{"order-error", "summary\"", "Decaf", "unavailable", "testId", "Customize your coffee"} {
			if bytes.Contains(data, []byte(private)) {
				t.Fatal("private check detail in", file)
			}
		}
		if file == "report.html" {
			for _, phrase := range []string{"1 of 1 check in scope", "Visible text at steps 1, 3, 5, 7", "3 of 4 confirmed", "The app showed the marked error."} {
				if !bytes.Contains(data, []byte(phrase)) {
					t.Fatal("missing progress or explanation", phrase)
				}
			}
		}
	}
	fixed.Store(true)
	retry := invokeJSON(t, 0, append([]string{"retest", "--run", out.Report.RunID, "--only", "customize", "--save"}, args...)...)
	if visits.Load() != 4 || retry.Report.RunID == out.Report.RunID || retry.Report.RetestOf != out.Report.RunID ||
		retry.Report.Hash != out.Report.Hash || retry.Report.Results[0].Workflow.Matched != 4 || retry.Report.Verdict != plan.Passed {
		t.Fatal(retry.text())
	}
	release := invokeJSON(t, 1, "readiness", "--root", args[1], "--plan", args[3], "--run", out.Report.RunID,
		"--plan", args[3], "--run", retry.Report.RunID).Readiness
	if len(release.Blockers) != 1 || !strings.Contains(release.Blockers[0].Evidence, "step 7") || !strings.Contains(release.Blockers[0].Evidence, "3 of 4") ||
		len(release.Checked) != 1 || !strings.Contains(release.Checked[0].Evidence, "4 of 4") || visits.Load() != 4 {
		t.Fatal("a second result hid the original workflow failure or repeated the visit")
	}
}

// TestLiveWorkflowStops keeps later steps and dependent visits out of the
// confirmed count. The second button would throw if clicked after the error.
func TestLiveWorkflowStops(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to verify a stopped workflow")
	}
	const page = `<!doctype html><h1 data-testid="title">Menu</h1>
	<button data-testid="next" onclick="document.querySelector('aside').hidden=false">Next</button>
	<aside data-testid="problem" hidden>private</aside>
	<button data-testid="confirm" onclick="throw Error('unexpected click')">Confirm</button>`
	target, visits := tastingServer(t, []byte(page))
	var doc plan.Document
	if err := json.Unmarshal(fixtureFile(t, workflowExample), &doc); err != nil {
		t.Fatal(err)
	}
	task := doc.Tasks[0]
	title := "Menu"
	task.Path, task.ErrorTestID = "/tasting", "problem"
	task.Steps = []browser.Step{
		{Action: "expectText", TestID: "title", Value: &title},
		{Action: "click", TestID: "next"},
		{Action: "click", TestID: "confirm"},
		{Action: "expectText", TestID: "title", Value: &title},
	}
	later := task
	later.ID, later.DependsOn = "later", []string{task.ID}
	doc.Tasks = []plan.Task{task, later}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	args := reviewedBrowserArgs(t, target, name, data)
	out := invokeJSON(t, 1, append([]string{"test", "--save"}, args...)...)
	if visits.Load() != 1 || len(out.Report.Results) != 2 {
		t.Fatal("unexpected dependent visit", out.text())
	}
	first, second := out.Report.Results[0], out.Report.Results[1]
	if first.Code != "SCREEN_ERROR" || first.FailedStep != 3 || first.Workflow.Matched != 1 ||
		second.Code != "PREREQUISITE_FAILED" || second.Workflow.Matched != 0 || second.Actual != 0 {
		t.Fatal(out.text())
	}
}

// TestLiveWorkflowScreens checks one screen at a time. A legitimate heading
// can mention errors. A busy, hidden or covered heading proves no usable result.
func TestLiveWorkflowScreens(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to verify rendered screens")
	}
	const heading = `<h1 data-testid="heading">Error prevention</h1>`
	for _, tc := range []struct{ name, body, code string }{
		{"hidden panel", heading + `<p data-testid="problem" hidden>private</p>`, ""},
		{"delayed heading", `<main aria-busy="true">` + heading + `</main><script>setTimeout(()=>document.querySelector('main').removeAttribute('aria-busy'),200)</script>`, ""},
		{"error replaces page", `<aside data-testid="problem">private</aside>`, "SCREEN_ERROR"},
		{"duplicate panel", heading + `<p data-testid="problem">one</p><p data-testid="problem">two</p>`, "ELEMENT_AMBIGUOUS"},
		{"duplicate heading", heading + heading, "ELEMENT_AMBIGUOUS"},
		{"blank", `<main></main>`, "ELEMENT_MISSING"},
		{"hidden", `<div style="opacity:0">` + heading + `</div>`, "ELEMENT_HIDDEN"},
		{"covered", heading + `<div style="position:fixed;inset:0;background:white"></div>`, "ELEMENT_COVERED"},
		{"still busy", `<main aria-busy="true">` + heading + `</main>`, "SCREEN_UNSETTLED"},
		{"wrong screen", `<h1 data-testid="heading">Access denied</h1>`, "TEXT_MISMATCH"},
		{"failed final audit", heading + `<input>`, "DOM_ISSUES"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, visits := tastingServer(t, []byte("<!doctype html>"+tc.body))
			var doc plan.Document
			if err := json.Unmarshal(fixtureFile(t, workflowExample), &doc); err != nil {
				t.Fatal(err)
			}
			task := &doc.Tasks[0]
			title := "Error prevention"
			task.Path, task.ErrorTestID = "/tasting", "problem"
			task.Steps = []browser.Step{{Action: "expectText", TestID: "heading", Value: &title}}
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			args := reviewedBrowserArgs(t, target, name, data)
			exit, matched, failed := 0, 1, 0
			if tc.code != "" {
				exit, matched, failed = 1, 0, 1
			}
			if tc.code == "DOM_ISSUES" {
				matched, failed = 1, 0
			}
			out := invokeJSON(t, exit, append([]string{"test", "--save"}, args...)...)
			row := out.Report.Results[0]
			if visits.Load() != 1 || row.Actual != 200 || row.Code != tc.code || row.FailedStep != failed ||
				row.Workflow == nil || row.Workflow.Matched != matched {
				t.Fatal(out.text())
			}
		})
	}
}
