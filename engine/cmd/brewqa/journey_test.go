package main

// The practice form never sends a booking. Test the approval boundary and compare
// what a visitor actually sees on the way to a local confirmation.

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// tastingServer serves only a disposable form. Even a single POST or follow-up request
// to an unexpected page fails the test.
func tastingServer(t *testing.T, html []byte) (string, *atomic.Int32) {
	t.Helper()
	var visits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits.Add(1)
		if r.Method != "GET" || r.URL.Path != "/tasting" || r.URL.RawQuery != "" {
			t.Error("unexpected form request")
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write(html); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &visits
}

// TestSubmitBeforeOpening rejects a whole plan before its first GET when only the later
// task asks to submit. Permission for an API write is deliberately insufficient.
func TestSubmitBeforeOpening(t *testing.T) {
	target, visits := tastingServer(t, nil)
	args := reviewedBrowserArgs(t, target, "chrome", fixtureFile(t, "packages/contracts/examples/americano-forms.v1.5.json"))
	review := invokeJSON(t, 0, "plan", args[0], args[1], args[2], args[3])
	if !strings.Contains(review.text(), "--allow-submit") {
		t.Fatal("permission absent from preview")
	}
	for _, grant := range []string{"--allow-write", "--allow-submit=false", "--suggest"} {
		got := invokeJSON(t, 2, append([]string{"test", grant}, args...)...)
		if got.Error != "ACTION_APPROVAL_REQUIRED" || got.Forms != nil || got.Report != nil || visits.Load() != 0 {
			t.Fatal(got)
		}
	}
	args[slices.Index(args, "--approve")+1] = "stale"
	got := invokeJSON(t, 2, append([]string{"test", "--allow-submit"}, args...)...)
	if got.Error != "APPROVAL_MISMATCH" || visits.Load() != 0 {
		t.Fatalf("stale fingerprint returned %s after %d visits", got.Error, visits.Load())
	}
}

// TestLiveFormJourney checks email validation, Next, Back and confirmation. The email's
// number must survive Back. Only the local event is allowed to reach the page handler.
func TestLiveFormJourney(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to check the local form journey")
	}
	target, visits := tastingServer(t, fixtureFile(t, "fixtures/browser/tasting.html"))
	args := reviewedBrowserArgs(t, target, name, fixtureFile(t, "packages/contracts/examples/americano-forms.v1.5.json"))
	first := invokeJSON(t, 0, append([]string{"test", "--allow-submit", "--suggest", "--save"}, args...)...)
	a, b := first.Forms["delivery"], first.Forms["confirmation"]
	if len(a.Changes) != 10 || len(b.Changes) != 12 || visits.Load() != 2 || len(a.Fields) != 2 || len(b.Fields) != 0 {
		t.Fatal(first.text())
	}
	if a.Changes[0].Visible != 2 || len(a.Changes[2].Added) != 1 || !a.Changes[2].Added[0].Required ||
		a.Changes[2].Added[0].Suggestion.Value != "sam@example.test" || a.Changes[7].Visible != 2 ||
		len(a.Changes[7].Removed) != 1 || a.Changes[7].Removed[0] != a.Changes[2].Added[0].ID {
		t.Fatal("lost conditional email", first.text())
	}
	if len(b.Changes[1].Added) != 1 || len(b.Changes[4].Removed) != 3 || len(b.Changes[7].Added) != 3 ||
		b.Changes[1].Added[0].ID != b.Changes[7].Added[2].ID || b.Changes[10].Action != "submit" ||
		!strings.Contains(first.text(), "Left view #") {
		t.Fatal("lost history", first.text())
	}
	if !b.Changes[1].Added[0].Invalid || len(b.Changes[2].Changed) != 1 || b.Changes[2].Changed[0].Invalid ||
		strings.Count(first.text(), `Try "sam@example.test"`) != 2 || !strings.Contains(first.text(), "no error flagged") {
		t.Fatal("lost advice or correction on the way to an empty confirmation screen", first.text())
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, args[1], first.Report.RunID, file)
		for _, word := range []string{"sam@example.test", "fieldId", "suggestion", "Sample confirmed", "valueMissing"} {
			if bytes.Contains(data, []byte(word)) {
				t.Fatalf("history leaked into %s", file)
			}
		}
	}
	// The old grant does not travel with a saved result. The non-submit task still works alone.
	retry := append([]string{"retest", "--run", first.Report.RunID}, args...)
	if out := invokeJSON(t, 2, append(retry, "--only", "confirmation")...); out.Error != "ACTION_APPROVAL_REQUIRED" || visits.Load() != 2 {
		t.Fatal(out)
	}
	if out := invokeJSON(t, 0, append(retry, "--only", "delivery")...); out.Forms != nil || len(out.Report.Results) != 1 || visits.Load() != 3 {
		t.Fatal(out)
	}
	if out := invokeJSON(t, 0, append(retry, "--only", "confirmation", "--allow-submit", "--forms")...); len(out.Forms["confirmation"].Changes) != 12 || visits.Load() != 4 {
		t.Fatal(out.text())
	}
}

// TestLiveFormFormats replaces an existing guest count and checks two different errors.
// A quantity of three is between two and six but violates the even-number rule.
func TestLiveFormFormats(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test number and address rules")
	}
	target, visits := tastingServer(t, []byte(`<!doctype html><form>
  <label>Guests<input type="number" min="2" max="6" step="2" value="2" data-testid="guests"></label>
  <label>Website<input type="url" data-testid="site"></label></form>`))
	doc := []byte(`{"schemaVersion":"1.5","planId":"rules","target":"http://127.0.0.1:4173","profile":"americano","tasks":[
  {"id":"range","kind":"browser","method":"GET","path":"/tasting","expect":{"status":200},"timeoutMs":15000,"dependsOn":[],"required":true,"audit":true,
  "steps":[{"action":"expectRequired","testId":"guests","value":"false"},
    {"action":"fill","testId":"guests","value":"3"},{"action":"expectValidity","testId":"guests","value":"stepMismatch"},
    {"action":"fill","testId":"guests","value":"8"},{"action":"expectValidity","testId":"guests","value":"rangeOverflow"},
    {"action":"fill","testId":"guests","value":"4"},{"action":"expectValidity","testId":"guests","value":"valid"},
    {"action":"fill","testId":"site","value":"https://example.test/"},{"action":"expectValidity","testId":"site","value":"valid"}]}]}`)
	args := reviewedBrowserArgs(t, target, name, doc)
	out := invokeJSON(t, 0, append([]string{"test", "--suggest"}, args...)...)
	fields := out.Forms["range"].Fields
	if visits.Load() != 1 || len(fields) != 2 || fields[0].Invalid || fields[0].Suggestion.Value != "2" ||
		fields[1].Suggestion.Value != "https://example.test/" {
		t.Fatal(out.text())
	}
}

// TestLiveFormRejections checks that an ordinary click never submits a form and that
// trying to rehearse with a missing answer gives a concrete failed step.
func TestLiveFormRejections(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test form rejections")
	}
	target, visits := tastingServer(t, []byte(`<!doctype html><form onsubmit="console.error('private-input')">
  <label>Email<input required type="email" data-testid="email"></label>
  <label>Passcode<input autocomplete="one-time-code" data-testid="code"></label>
  <span id="label">Account number</span><input type="number" aria-labelledby="label" data-testid="account">
  <button type="submit" data-testid="send">Send</button></form>`))
	const doc = `{"schemaVersion":"1.5","planId":"stop","target":"http://127.0.0.1:4173","profile":"americano","tasks":[
  {"id":"safe","kind":"browser","method":"GET","path":"/tasting","expect":{"status":200},"timeoutMs":15000,"dependsOn":[],"required":true,"audit":true,
  "steps":[%s,{"action":"expectVisible","testId":"email"}]}]}`
	for i, tc := range []struct {
		step, code string
		status     int
	}{
		{`{"action":"click","testId":"send"}`, "BROWSER_ACTION_DENIED", 2},
		{`{"action":"submit","testId":"send"}`, "FORM_INVALID", 1},
		{`{"action":"fill","testId":"code","value":"Sam"}`, "BROWSER_ACTION_DENIED", 2},
		{`{"action":"fill","testId":"account","value":"1"}`, "BROWSER_ACTION_DENIED", 2},
		{`{"action":"expectValidity","testId":"email","value":"valid"}`, "VALIDITY_MISMATCH", 1},
		{`{"action":"expectRequired","testId":"email","value":"false"}`, "REQUIRED_MISMATCH", 1},
		{`{"action":"expectHidden","testId":"email"}`, "ELEMENT_VISIBLE", 1},
		{`{"action":"expectHidden","testId":"typo"}`, "ELEMENT_MISSING", 1},
	} {
		args := reviewedBrowserArgs(t, target, name, []byte(fmt.Sprintf(doc, tc.step)))
		out := invokeJSON(t, tc.status, append([]string{"test", "--forms", "--allow-submit"}, args...)...)
		if out.Report == nil || out.Report.Results[0].Code != tc.code || out.Report.Results[0].FailedStep != 1 || visits.Load() != int32(i+1) {
			t.Fatal(tc.code, out)
		}
		if tc.status != 1 || tc.code == "ELEMENT_MISSING" {
			continue
		}
		want := "The page opened."
		if tc.code == "FORM_INVALID" {
			want = "rehearsal stopped"
		}
		if !strings.Contains(out.text(), want) {
			t.Fatal("missing field explanation", out.text())
		}
	}
}
