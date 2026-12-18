package main

// Protect field privacy and verify that the inventory follows what the user can actually see.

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

// TestFormsRequireReviewedAudit rejects a field request without a reviewed audit. Even a valid
// greeting plan cannot grant access to extra page checks by itself.
func TestFormsRequireReviewedAudit(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	dir, review := browserFixture(t, srv.URL)
	args := []string{"test", "--forms", "--root", dir, "--plan", "plan.json", "--profile", "americano", "--browser", "chrome", "--target", srv.URL, "--approve"}
	for _, tc := range []struct{ hash, want string }{
		{"stale", "APPROVAL_MISMATCH"}, {review.Hash, "FORM_AUDIT_REQUIRED"},
	} {
		got := invokeJSON(t, 2, append(args, tc.hash)...)
		if got.Error != tc.want || got.Forms != nil || hits.Load() != 0 {
			t.Fatal(got)
		}
		if got := invokeJSON(t, 2, append(args, tc.hash, "--suggest")...); got.Error != tc.want || got.Forms != nil || hits.Load() != 0 {
			t.Fatal("suggestions bypassed the audit", got.Error)
		}
	}
}

// reviewedBrowserArgs points a known plan at an isolated test server and previews it before
// use. The caller still chooses extra grants such as permission to rehearse submission.
func reviewedBrowserArgs(t *testing.T, target, name string, data []byte) []string {
	t.Helper()
	dir := t.TempDir()
	data = bytes.Replace(data, []byte("http://127.0.0.1:4173"), []byte(target), 1)
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	scope := []string{"--root", dir, "--plan", "plan.json"}
	preview := invokeJSON(t, 0, append([]string{"plan"}, scope...)...)
	return append(scope, "--target", target, "--approve", preview.Review.Hash, "--profile", "americano", "--browser", name)
}

// TestLiveSuggestions checks lengths, number steps, ranges and the cases where an owner must
// choose. For example, a three-letter name fits while a longer example would be cut off.
func TestLiveSuggestions(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to test suggested field values")
	}
	const page = `<!doctype html><form>
<label>Full name<input minlength="3" maxlength="3"></label>
<label>Email<input type="email" value="private-input" maxlength="11"></label>
<label>Quantity<input type="number" min="4" max="15" step="3"></label>
<label>Due<input type="date" min="2029-01-01" max="2031-01-01"></label>
<label>Notes<textarea minlength="30"></textarea></label>
<label>Other<input type="number" min="3000"></label>
<label>Code<input pattern="private-input"></label>
<label>Reason<input name="private-input"></label>
<label>Choose<select><option>private-input</option></select></label>
<label>One time code<input type="number"></label>
<label>Private<input type="password"></label>
<label>Card<input type="number" autocomplete="cc-number"></label>
<label>Picture<input type="file"></label>
<label>Check<input type="checkbox"></label>
<label>Fixed<input readonly type="email"></label>
<label>Off<input disabled type="number"></label>
<span id="label">Account number</span><input aria-labelledby="label" type="number">
<label>Steps<input type="number" value="7" step="3" max="11"></label>
<label>Amount<input type="number" min="6" max="11" step="4" value="7"></label>
<label>Due<input type="date" max="2020-01-01"></label>
</form><script>
for(const event of ['input','change','submit','invalid']) document.addEventListener(event,()=>console.error('private-input'),true);
</script>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/options" {
			t.Error("unexpected request")
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write([]byte(page)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	args := reviewedBrowserArgs(t, srv.URL, name, fixtureFile(t, "fixtures/browser/inspect-options.json"))
	out := invokeJSON(t, 0, append([]string{"test", "--suggest", "--save"}, args...)...)
	fields := out.Forms["options"].Fields
	if len(fields) != 20 || !strings.Contains(out.text(), `Try "Sam"`) || strings.Contains(out.text(), "private-input") {
		t.Fatal(out.text())
	}
	if !fields[16].Sensitive || fields[16].Suggestion.Question == "" || fields[16].Suggestion.Value != "" ||
		fields[17].Suggestion.Value != "1" || fields[18].Suggestion.Value != "10" || fields[19].Suggestion.Question == "" {
		t.Fatal("misread a private label, number step base or date range", out.text())
	}
	for i, want := range []string{"Sam", "a@b.test", "10", "2030-05-14", "", "", "", "", "", "", "", "", "", "", "", ""} {
		s := fields[i].Suggestion
		if s == nil || s.Value != want || s.Reason == "" || (s.Question != "") != (want == "" && i < 14) {
			t.Fatalf("field %d gave %+v", i+1, s)
		}
	}
	for _, file := range []string{"summary.json", "events.jsonl", "report.html"} {
		data := readArtifact(t, args[1], out.Report.RunID, file)
		if bytes.Contains(data, []byte("a@b.test")) || bytes.Contains(data, []byte("private-input")) || bytes.Contains(data, []byte("suggestion")) {
			t.Fatal("field data persisted")
		}
	}
	again := invokeJSON(t, 0, append([]string{"retest", "--forms", "--run", out.Report.RunID, "--only", "options"}, args...)...)
	if again.Forms["options"].Fields[0].Suggestion != nil {
		t.Fatal("example collection needs a new opt-in")
	}
}

// TestLiveFormDiscovery checks a form before and after an extra section appears. It also
// verifies that private values are absent, missing labels still fail and an oversized form
// reports omitted fields.
func TestLiveFormDiscovery(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER to inspect rendered fields")
	}
	const page = `<!doctype html>
<script>history.replaceState({index:0},'')</script>
<form id="a">
<label>private-input <input type=email name="private-input" value="private-input" required maxlength="64"></label>
<input type=hidden value="private-input"><input type=submit>
<label><input type=password readonly value="private-input">Secret</label>
<label><select multiple disabled><option>private-input</option></select>Choices</label>
</form>
<form id="b"><textarea aria-label="Note"></textarea>
<button type=button data-testid="more" onclick="document.querySelector('section').hidden=false">More</button>
<section hidden><label>Upload <input type=file data-testid="upload"></label></section></form>
<input form="a" inputmode="numeric" aria-label="private-input" autocomplete="one-time-code">
<div role=combobox aria-label="Pick" aria-required=true>Choice</div>`
	var extra atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/" {
			t.Error("unexpected request")
			w.WriteHeader(403)
			return
		}
		body := page
		if extra.Load() {
			body += "<input>" + strings.Repeat(`<input aria-label="item">`, 260)
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	doc := fmt.Sprintf(`{"schemaVersion":"1.4","planId":"fields","target":%q,"profile":"americano","tasks":[
	{"id":"initial","kind":"browser","method":"GET","path":"/","expect":{"status":200},"timeoutMs":15000,"dependsOn":[],"required":true,"audit":true},
	{"id":"expanded","kind":"browser","method":"GET","path":"/","expect":{"status":200},"timeoutMs":15000,"dependsOn":[],"required":true,"audit":true,
	"steps":[{"action":"click","testId":"more"},{"action":"expectVisible","testId":"upload"}]}]}`, srv.URL)
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	scope := []string{"--root", dir, "--plan", "plan.json"}
	preview := invokeJSON(t, 0, append([]string{"plan"}, scope...)...)
	args := append(scope, "--target", srv.URL, "--approve", preview.Review.Hash, "--profile", "americano", "--browser", name)
	first := invokeJSON(t, 0, append([]string{"test", "--save", "--forms"}, args...)...)
	a, b := first.Forms["initial"], first.Forms["expanded"]
	if len(a.Fields) != 6 || a.Hidden != 2 || len(b.Fields) != 7 || b.Hidden != 1 || b.Omitted != 0 {
		t.Fatalf("wrong states: %+v %+v", a, b)
	}
	f := b.Fields
	if f[0].Form != 1 || f[0].Kind != "email" || !f[0].Required || !f[0].Constrained || !f[0].Labeled ||
		!f[1].ReadOnly || !f[1].Sensitive || !f[2].Disabled || !f[2].Multiple ||
		f[3].Form != 2 || f[3].Kind != "textarea" || !f[4].Sensitive || f[4].Kind != "file" ||
		f[5].Form != 1 || !f[5].Sensitive || f[5].InputMode != "numeric" || f[6].Form != 0 || f[6].Kind != "custom" || !f[6].Required {
		t.Fatal(f)
	}
	if strings.Contains(first.text(), "private-input") || !strings.Contains(first.text(), "Form 2, field 5, file") {
		t.Fatal("unsafe or missing description")
	}
	for _, file := range []string{"events.jsonl", "summary.json", "report.html"} {
		data := readArtifact(t, dir, first.Report.RunID, file)
		if bytes.Contains(data, []byte("private-input")) || bytes.Contains(data, []byte("sensitive")) {
			t.Fatal("inventory persisted")
		}
	}
	retest := append([]string{"retest", "--run", first.Report.RunID, "--only", "initial"}, args...)
	if out := invokeJSON(t, 0, retest...); out.Forms != nil {
		t.Fatal("collected without opt-in")
	}
	extra.Store(true)
	failed := invokeJSON(t, 1, append(retest, "--forms")...)
	inventory := failed.Forms["initial"]
	if len(failed.Forms) != 1 || len(inventory.Fields) != 256 || inventory.Omitted != 11 || inventory.Fields[6].Labeled ||
		failed.Report.Results[0].Code != "DOM_ISSUES" || !strings.Contains(failed.text(), "check the missing label") {
		t.Fatal("lost audit failure or inventory limit")
	}
}
