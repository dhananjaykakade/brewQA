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
