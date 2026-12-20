package evidence

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// TestRecordingStore rejects edits even when the file still looks like a
// recording. Changing a choice must never silently change the next replay.
func TestRecordingStore(t *testing.T) {
	root := project(t)
	hash := strings.Repeat("a", 64)
	first := browser.Gesture{Choice: 1, Stamp: strings.Repeat("b", 64)}
	second := browser.Gesture{Choice: 2, Stamp: strings.Repeat("c", 64)}
	for _, bad := range [][]browser.Gesture{nil, {first, first}, {{Choice: 11, Stamp: hash}}, {{Choice: 1, Stamp: "private-input"}}} {
		if _, err := SaveRecording(root, hash, "chrome", bad); err == nil {
			t.Fatal("unsafe action stored")
		}
	}
	for _, bad := range []string{"../runs/file", strings.Repeat("x", 32), hash} {
		if _, _, err := ReadRecording(root, bad); err == nil {
			t.Fatal("unsafe path accepted")
		}
	}
	steps := []browser.Gesture{second, first}
	id, err := SaveRecording(root, hash, "chrome", steps)
	if err != nil {
		t.Fatal(err)
	}
	copyID, err := SaveRecording(root, hash, "chrome", steps)
	if err != nil || copyID == id {
		t.Fatal("overwrote the prior recording", err)
	}
	saved, approval, err := ReadRecording(root, id)
	if err != nil || len(approval) != 64 || approval == hash || !reflect.DeepEqual(saved.Actions, steps) {
		t.Fatal(err)
	}
	path := filepath.Join(".brewqa", "recordings", id, "recording.json")
	original, err := root.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		bytes.Replace(original, []byte(`"choice":2`), []byte(`"choice":3`), 1),
		bytes.Replace(original, []byte(`"choice":2`), []byte(`"choice":1,"choice":2`), 1),
		bytes.Replace(original, []byte(`"choice":2`), []byte(`"choice":2,"value":"private-input"`), 1),
		append(original, ' '), bytes.Repeat([]byte("a"), maxSummaryBytes+1),
	} {
		if bytes.Equal(original, bad) {
			t.Fatal("stale mutation")
		}
		if err := root.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ReadRecording(root, id); err == nil {
			t.Fatal("accepted altered recording")
		}
	}
	if err := root.Rename(path, path+".tmp"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadRecording(root, id); err == nil {
		t.Fatal("accepted incomplete recording")
	}
	if err := root.WriteFile(filepath.Join(".brewqa", "recordings", copyID, "recording.json"), original, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadRecording(root, copyID); err == nil {
		t.Fatal("accepted recording under another ID")
	}
}

// TestRecordingPath protects the operator's files. Even a regular file named
// recordings must stop a new save without the existing content being replaced.
func TestRecordingPath(t *testing.T) {
	root := project(t)
	if err := root.Mkdir(".brewqa", 0700); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(".brewqa/recordings", []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("a", 64)
	if _, err := SaveRecording(root, hash, "chrome", []browser.Gesture{{Choice: 1, Stamp: hash}}); err == nil {
		t.Fatal("saved in a file")
	}
	data, err := os.ReadFile(filepath.Join(root.Name(), ".brewqa", "recordings"))
	if err != nil || string(data) != "unchanged" {
		t.Fatal("touched an existing file", err)
	}
}

// TestChangedTargetEvidence keeps the meaning of a blocked action consistent
// across the CLI and viewer. A final text mismatch is a different result.
func TestChangedTargetEvidence(t *testing.T) {
	row := TaskResult{ID: "drink", Required: true, Kind: "browser", Browser: "chrome", Audit: true, Steps: 4, FailedStep: 2,
		Workflow: &browser.Workflow{Checkpoints: []int{1, 4}, Matched: 1},
		Result:   httpcheck.Result{Outcome: "BLOCKED", Code: "REPLAY_TARGET_CHANGED", Expected: 200, Actual: 200}}
	if !row.validWorkflow() {
		t.Fatal("rejected a stopped action")
	}
	for _, change := range []func(*TaskResult){
		func(r *TaskResult) { r.Workflow = nil }, func(r *TaskResult) { r.FailedStep = 1 },
		func(r *TaskResult) { r.FailedStep = 4 }, func(r *TaskResult) { r.Outcome = "FAIL" },
		func(r *TaskResult) { r.Actual = 404 }, func(r *TaskResult) { r.Required = false },
		func(r *TaskResult) { r.Workflow = &browser.Workflow{Checkpoints: []int{1, 4}, Matched: 2} },
	} {
		bad := row
		change(&bad)
		if bad.validWorkflow() {
			t.Fatal("invalid stopped replay", bad)
		}
	}
}
