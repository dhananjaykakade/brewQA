package main

// Exercise screenshot permissions and compare a deliberately changed receipt with the
// reference.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// TestDraftAndCaptureApproval checks that a draft stays offline and a screenshot requires both
// capture permission and saving. Neither option is enough alone.
func TestDraftAndCaptureApproval(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{"package.json": `{"dependencies":{"vite":"1"}}`, "index.html": "<title>private-input</title>"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	target := "http://127.0.0.1:4173"
	opts := []string{"draft", "--root", dir, "--target", target, "--audit", "--capture"}
	draft := invokeJSON(t, 0, opts...)
	if !json.Valid([]byte(draft.text())) || !draft.Review.Plan.Tasks[0].Audit || draft.Review.Plan.Tasks[0].Visual.Mode != "capture" {
		t.Fatal(draft)
	}
	if _, err := os.Stat(filepath.Join(dir, ".brewqa")); !os.IsNotExist(err) {
		t.Fatal("draft wrote data")
	}
	if got := invokeJSON(t, 2, append(opts, "--path", "/unknown")...); got.Error != "PAGE_NOT_DISCOVERED" {
		t.Fatal(got)
	}
	if err := os.WriteFile(filepath.Join(dir, "plan.json"), []byte(draft.text()), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"test", "--root", dir, "--plan", "plan.json", "--profile", "americano", "--target", target, "--browser", "chrome", "--approve", draft.Review.Hash}
	if got := invokeJSON(t, 2, append(args, "--save")...); got.Error != "ACTION_APPROVAL_REQUIRED" {
		t.Fatal(got)
	}
	if got := invokeJSON(t, 2, append(args, "--allow-screenshots")...); got.Error != "SCREENSHOT_SAVE_REQUIRED" {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".brewqa")); !os.IsNotExist(err) {
		t.Fatal("wrote evidence without approval")
	}
}

// TestLiveVisualRegression uses a real browser to catch a changed color and page issues. A
// clean reference gives a known starting point for the comparison.
func TestLiveVisualRegression(t *testing.T) {
	name := os.Getenv("BREWQA_TEST_BROWSER")
	if name == "" {
		t.Skip("set BREWQA_TEST_BROWSER for real screenshot checks")
	}
	dir := t.TempDir()
	receipt := fixtureFile(t, "fixtures/browser/receipt.html")
	var mode atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/receipt" {
			t.Error("unexpected request")
			w.WriteHeader(404)
			return
		}
		page := string(receipt)
		switch mode.Load() {
		case 1:
			page = strings.ReplaceAll(page, "#21483b", "#912d31")
		case 2:
			page = strings.Replace(page, "</body>", `<input id="x" value="private-input"><button id="x"></button><div style="width:1600px"></div></body>`, 1)
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write([]byte(page)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	var doc plan.Document
	if err := json.Unmarshal(fixtureFile(t, "packages/contracts/examples/americano-visual.v1.4.json"), &doc); err != nil {
		t.Fatal(err)
	}
	doc.Target = srv.URL
	// Save the current picture rules and preview them again to obtain the matching approval.
	prepare := func() []string {
		t.Helper()
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "plan.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		preview := invokeJSON(t, 0, "plan", "--root", dir, "--plan", "plan.json")
		return []string{"--root", dir, "--plan", "plan.json", "--target", srv.URL, "--profile", "americano", "--browser", name, "--approve", preview.Review.Hash, "--save", "--allow-screenshots"}
	}
	first := invokeJSON(t, 0, append([]string{"test"}, prepare()...)...).Report
	shot := first.Results[0].Visual
	if shot == nil {
		t.Fatal("missing PNG")
	}
	file := "shot-" + shot.SHA256 + ".png"
	data := readArtifact(t, dir, first.RunID, file)
	if _, err := visual.Decode(data); err != nil || visual.Digest(data) != shot.SHA256 {
		t.Fatal(err)
	}
	limit := 0
	doc.Tasks[0].Visual = &visual.Spec{Mode: "compare", BaselineRun: first.RunID, SHA256: shot.SHA256, MaxChangedPixels: &limit}
	args := prepare()
	mode.Store(1)
	changed := invokeJSON(t, 1, append([]string{"test"}, args...)...).Report
	row := changed.Results[0]
	if row.Code != "VISUAL_MISMATCH" || row.Visual == nil || !row.Visual.Mismatch() || row.Visual.DiffSHA256 == "" {
		t.Fatal(row)
	}
	diff := readArtifact(t, dir, changed.RunID, "diff-"+row.Visual.DiffSHA256+".png")
	if visual.Digest(diff) != row.Visual.DiffSHA256 || !bytes.Contains(readArtifact(t, dir, changed.RunID, "report.html"), []byte("Difference map")) {
		t.Fatal("missing evidence")
	}
	mode.Store(0)
	retry := invokeJSON(t, 0, append([]string{"retest", "--run", changed.RunID, "--only", "receipt"}, args...)...).Report
	if *retry.Results[0].Visual.ChangedPixels != 0 || retry.RetestOf != changed.RunID {
		t.Fatal(retry)
	}
	mode.Store(2)
	audit := invokeJSON(t, 1, append([]string{"test"}, args...)...).Report
	if audit.Results[0].Code != "DOM_ISSUES" || len(audit.Results[0].Issues) < 4 || audit.Results[0].Visual == nil {
		t.Fatal(audit)
	}
	for _, artifact := range []string{"events.jsonl", "summary.json", "report.html"} {
		data := readArtifact(t, dir, audit.RunID, artifact)
		if bytes.Contains(data, []byte("private-input")) || bytes.Contains(data, []byte("Order ready")) || bytes.Contains(data, []byte("iVBOR")) {
			t.Fatal("private data in report")
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".brewqa", "runs", first.RunID, file), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if out := invokeJSON(t, 2, append([]string{"test"}, args...)...); out.Error != "BASELINE_INVALID" {
		t.Fatal(out)
	}
}
