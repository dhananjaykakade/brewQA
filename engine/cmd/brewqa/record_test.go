package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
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

// recordingExample points to the menu used in the walkthrough and both contract tests.
const recordingExample = "packages/contracts/examples/americano-recording.v1.8.json"

// TestMenuInput accepts numbers only. A pasted name, cancelled visit or
// disconnected terminal must never become the next answer or a saved action.
func TestMenuInput(t *testing.T) {
	for _, input := range []string{"q\n", "private-input\n", "01\n", "-1\n", "11\n", strings.Repeat("x", 200), ""} {
		var prompt bytes.Buffer
		pick := menuPicker(strings.NewReader(input), &prompt)
		if pick(t.Context(), []browser.Option{{Number: 2, Label: "Add milk", Action: "click"}}, 0) != -1 ||
			!strings.Contains(prompt.String(), "2. Add milk") || strings.Contains(prompt.String(), "private-input") {
			t.Fatal("invalid menu selection")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	in, out := io.Pipe()
	cancel()
	if menuPicker(in, io.Discard)(ctx, nil, 0) != -1 {
		t.Fatal("cancelled picker continued")
	}
	if err := out.Close(); err != nil {
		t.Error(err)
	}
	if err := in.Close(); err != nil {
		t.Error(err)
	}
}

// TestRecordingHints explains how to recover in a terminal but keeps JSON
// errors predictable. A missing file, for example, never echoes its path.
func TestRecordingHints(t *testing.T) {
	target, _ := tastingServer(t, nil)
	args := reviewedBrowserArgs(t, target, "chrome", fixtureFile(t, recordingExample))
	for _, tc := range []struct {
		args []string
		want string
	}{
		{append([]string{"record"}, args...), "menu fingerprint"},
		{append([]string{"record", "--save"}, append(slices.Clone(args), "--approve", "bad")...), "full SHA-256"},
		{append([]string{"plan", "--recording", "private-input"}, args[:4]...), "32-character recording ID"},
		{append([]string{"test"}, args...), "plan --recording ID"},
	} {
		var out, problems bytes.Buffer
		if run(t.Context(), tc.args, &out, &problems) != 2 || out.Len() != 0 ||
			!strings.Contains(problems.String(), tc.want) || strings.Contains(problems.String(), "private-input") {
			t.Fatal("unexpected recovery hint", problems.String())
		}
	}
	if recordingHint("test", "APPROVAL_MISMATCH") != "" || !strings.Contains(recordingHint("replay", "APPROVAL_MISMATCH"), "Replay SHA-256") {
		t.Fatal("wrong approval advice")
	}
}

// TestMenuGrants denies an old approval, missing save permission, a direct
// test of a menu, a file path in place of an ID and a silent submit attempt.
func TestMenuGrants(t *testing.T) {
	target, hits := tastingServer(t, nil)
	args := reviewedBrowserArgs(t, target, "chrome", fixtureFile(t, recordingExample))
	preview := invokeJSON(t, 0, append([]string{"plan"}, args[:4]...)...).text()
	for _, phrase := range []string{"1. Change the blend", "2. Add milk", "Decaf with milk", "order-error", "three minutes"} {
		if !strings.Contains(preview, phrase) {
			t.Fatal("menu missing", phrase)
		}
	}
	for _, tc := range []struct {
		command, code string
		extra         []string
	}{
		{"record", "RECORDING_APPROVAL_REQUIRED", nil},
		{"record", "APPROVAL_MISMATCH", []string{"--save", "--approve", "stale"}},
		{"record", "APPROVAL_MISMATCH", []string{"--save", "--target", target + "/"}},
		{"record", "INVALID_ARGUMENTS", []string{"--save", "--allow-submit"}},
		{"test", "RECORDING_REQUIRED", []string{"--allow-submit"}},
		{"replay", "INVALID_ARGUMENTS", nil},
		{"replay", "RECORDING_INVALID", []string{"--recording", "../private-input"}},
	} {
		out := invokeJSON(t, 2, append(append([]string{tc.command}, args...), tc.extra...)...)
		if out.Error != tc.code || out.RecordingID != "" || out.Report != nil {
			t.Fatal(tc.command, out.Error)
		}
	}
	if hits.Load() != 0 {
		t.Fatal("visited without permission")
	}
	if _, err := os.Stat(filepath.Join(args[1], ".brewqa")); !os.IsNotExist(err) {
		t.Fatal("created evidence before approval")
	}
}

// TestLiveRecordReplay records the reverse of the menu order. The replay must
// stop on a changed control even with the same ID, route and HTTP 200 result.
func TestLiveRecordReplay(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test recording and replay")
	}
	original := string(fixtureFile(t, "fixtures/browser/options.html"))
	var html atomic.Value
	html.Store(original)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != "GET" || r.URL.RequestURI() != "/options" {
			t.Error("unexpected recording request")
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := io.WriteString(w, html.Load().(string)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	args := reviewedBrowserArgs(t, srv.URL, name, fixtureFile(t, recordingExample))
	var prompt bytes.Buffer
	jsonMode := false
	capture := append([]string{"record", "--save"}, args...)
	recorded := recordCommand(t.Context(), capture, &jsonMode, strings.NewReader("2\n1\n0\n"), &prompt)
	id := recorded.RecordingID
	if recorded.Error != "" || len(id) != 32 || hits.Load() != 1 || !strings.Contains(prompt.String(), "Add milk") ||
		strings.Contains(prompt.String(), "decaf") || !strings.Contains(recorded.text(), id) {
		t.Fatal(recorded.Error, prompt.String())
	}
	ref := []string{"--recording", id}
	read := append(append([]string{"plan"}, args[:4]...), ref...)
	preview := invokeJSON(t, 0, read...)
	r := preview.Replay
	if r == nil || r.Hash == args[7] || r.PlanHash != args[7] || r.ID != id || r.Browser != name ||
		len(r.Actions) != 2 || r.Actions[0].Number != 2 || r.Actions[1].Number != 1 ||
		!strings.Contains(preview.text(), "2. Add milk") || strings.Contains(preview.text(), "decaf") {
		t.Fatal("wrong review order")
	}
	data, err := os.ReadFile(filepath.Join(args[1], ".brewqa", "recordings", id, "recording.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"summary", "blend", "decaf", "milk", "order-error", "/options", srv.URL} {
		if bytes.Contains(data, []byte(term)) {
			t.Fatal("private detail in recording")
		}
	}
	play := append(append([]string{"replay", "--save"}, args...), ref...)
	for _, flags := range [][]string{nil, {"--approve", id}, {"--approve", r.Hash, "--browser", "unsupported"}, {"--approve", r.Hash, "--target", srv.URL + "/"}} {
		out := invokeJSON(t, 2, append(slices.Clone(play), flags...)...)
		if out.Report != nil || out.Error == "" || hits.Load() != 1 {
			t.Fatal("wrong grant started replay")
		}
	}
	play[slices.Index(play, "--approve")+1] = r.Hash
	for _, extra := range []string{"--forms", "--suggest", "--allow-submit", "--allow-screenshots", "--allow-write"} {
		out := invokeJSON(t, 2, append(slices.Clone(play), extra)...)
		if out.Error != "RECORDING_SCOPE_DENIED" || hits.Load() != 1 {
			t.Fatal("unreviewed option accepted", extra, out.Error)
		}
	}
	good := invokeJSON(t, 0, play...)
	if good.Report.Hash != r.Hash || good.Report.Results[0].Workflow.Matched != 2 {
		t.Fatal(good.text())
	}
	release := invokeJSON(t, 2, "readiness", "--root", args[1], "--plan", args[3], "--recording", id, "--run", good.Report.RunID).Readiness
	if len(release.Checked) != 1 || release.Checked[0].Area != "Visible workflow" || strings.Contains(release.Text(), id) {
		t.Fatal("replay did not match its recording or exposed the recording ID")
	}
	without := invokeJSON(t, 2, "readiness", "--root", args[1], "--plan", args[3], "--run", good.Report.RunID).Readiness
	if len(without.Checked) != 0 || without.Missing[0].Area != "Saved run" {
		t.Fatal("credited a replay without its recording")
	}
	var failed string
	for _, tc := range []struct {
		from, to string
		step     int
	}{
		{" Milk", " Different label", 2},
		{`type="checkbox"`, `type="radio"`, 2},
		{`data-testid="milk"`, `data-testid="other"`, 2},
		{`type="checkbox"`, `type="checkbox" checked`, 2},
		{`type="checkbox"`, `type="checkbox" aria-checked="mixed"`, 2},
		{`<label><input`, `<form><label><input`, 2},
		{`>Decaf<`, `>Another option<`, 3},
		{`</body>`, `<input type="checkbox" data-testid="milk"></body>`, 2},
	} {
		// An accepted click on the wrong control would also raise a page error.
		page := strings.Replace(original, tc.from, tc.to, 1)
		if tc.step == 2 {
			page = strings.Replace(page, `data-testid="milk"`, `data-testid="milk" onclick="throw Error('unexpected click')"`, 1)
		}
		html.Store(page)
		out := invokeJSON(t, 2, play...)
		result := out.Report.Results[0]
		if out.Report.Verdict != plan.Incomplete || result.Actual != 200 || result.Outcome != "BLOCKED" ||
			result.Code != "REPLAY_TARGET_CHANGED" || result.FailedStep != tc.step || result.Workflow.Matched != 1 {
			t.Fatal(tc.from, out.text())
		}
		failed = out.Report.RunID
	}
	for _, file := range []string{"events.jsonl", "summary.json", "report.html"} {
		b := readArtifact(t, args[1], failed, file)
		for _, term := range []string{"targetSHA256", "decaf", "blend", "Another option", "Add milk"} {
			if bytes.Contains(b, []byte(term)) {
				t.Fatal("recording details in", file)
			}
		}
		if file == "report.html" && !bytes.Contains(b, []byte("recorded control changed")) {
			t.Fatal("missing explanation")
		}
	}
	html.Store(original)
	retry := append([]string{"retest", "--run", failed, "--only", "drink"}, play[1:]...)
	retested := invokeJSON(t, 0, retry...)
	if retested.Report.RetestOf != failed || retested.Report.Hash != r.Hash || retested.Report.Results[0].Workflow.Matched != 2 {
		t.Fatal("incorrect retest")
	}
	before := hits.Load()
	file := filepath.Join(args[1], args[3])
	menu, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, bytes.Replace(menu, []byte("decaf"), []byte("regular"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range [][]string{read, play, retry} {
		if out := invokeJSON(t, 2, cmd...); out.Error != "RECORDING_PLAN_MISMATCH" || hits.Load() != before {
			t.Fatal("changed plan accepted", out.Error)
		}
	}
}

// TestLiveRecordingPrivacy reveals a text box only after a section opens.
// Sensitive fields and submit buttons never become choices. The tester can
// discard the visit or finish it without storing the name they practised with.
func TestLiveRecordingPrivacy(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test dynamic recording")
	}
	const page = `<!doctype html><h1 data-testid="title">Order</h1>
	<form><details><summary data-testid="section">Open</summary>
	<label>Example<input data-testid="address" oninput="document.querySelector('h1').textContent='Ready'"></label></details>
	<label>Password<input data-testid="secret" type="password"></label>
	<label>One time code<input data-testid="pin" type="text"></label>
	<label>Code<input data-testid="api-key" type="text"></label>
	<button data-testid="confirm" type="submit">Confirm</button></form>`
	target, _ := tastingServer(t, []byte(page))
	var doc plan.Document
	if err := json.Unmarshal(fixtureFile(t, recordingExample), &doc); err != nil {
		t.Fatal(err)
	}
	start, finish, answer := "Order", "Ready", "Sample Answer"
	task := &doc.Tasks[0]
	task.Path = "/tasting"
	task.Steps = []browser.Step{{Action: "expectText", TestID: "title", Value: &start}, {Action: "expectText", TestID: "title", Value: &finish}}
	task.Choices = []browser.Choice{
		{Label: "Show section", Step: browser.Step{Action: "toggle", TestID: "section"}},
		{Label: "Enter example", Step: browser.Step{Action: "fill", TestID: "address", Value: &answer}},
		{Label: "Unavailable password", Step: browser.Step{Action: "fill", TestID: "secret", Value: &answer}},
		{Label: "Unavailable code", Step: browser.Step{Action: "fill", TestID: "pin", Value: &answer}},
		{Label: "Unavailable private ID", Step: browser.Step{Action: "fill", TestID: "api-key", Value: &answer}},
		{Label: "Unavailable submit", Step: browser.Step{Action: "click", TestID: "confirm"}},
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	args := reviewedBrowserArgs(t, target, name, data)
	capture := append([]string{"record", "--save"}, args...)
	jsonMode := false
	for _, tc := range []struct{ input, code string }{
		{"1\nq\n", "RECORDING_CANCELLED"}, {"2\n", "RECORDING_CHOICE_DENIED"},
		{"1\n1\n", "RECORDING_CHOICE_DENIED"}, {"1\n0\n", "TEXT_MISMATCH"},
	} {
		out := recordCommand(t.Context(), capture, &jsonMode, strings.NewReader(tc.input), io.Discard)
		if out.Error != tc.code || out.RecordingID != "" {
			t.Fatal(out.Error, tc.code)
		}
	}
	if _, err := os.Stat(filepath.Join(args[1], ".brewqa")); !os.IsNotExist(err) {
		t.Fatal("saved an unfinished recording")
	}
	var b bytes.Buffer
	out := recordCommand(t.Context(), capture, &jsonMode, strings.NewReader("1\n2\n0\n"), &b)
	if out.Error != "" || strings.Contains(b.String(), "Unavailable") || strings.Contains(b.String(), answer) ||
		strings.Count(b.String(), "Enter example") != 1 {
		t.Fatal("menu leaked an unsafe option", out.Error, b.String())
	}
	raw, err := os.ReadFile(filepath.Join(args[1], ".brewqa", "recordings", out.RecordingID, "recording.json"))
	if err != nil || bytes.Contains(raw, []byte(answer)) || bytes.Contains(raw, []byte("address")) {
		t.Fatal("unsafe saved recording", err)
	}
	ref := []string{"--recording", out.RecordingID}
	preview := invokeJSON(t, 0, append(append([]string{"plan"}, args[:4]...), ref...)...)
	if strings.Contains(preview.text(), answer) || strings.Contains(preview.text(), "address") {
		t.Fatal("review contains an answer or test ID")
	}
	args[7] = preview.Replay.Hash
	result := invokeJSON(t, 0, append(append([]string{"replay"}, args...), ref...)...)
	if result.Report.Results[0].Workflow.Matched != 2 {
		t.Fatal("expected two confirmations")
	}
}
