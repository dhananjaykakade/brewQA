// Package evidence stores local reports and redacted recordings.
// A request URL, plan or response must stay outside this boundary.
package evidence

// Keep a local record only when saving was approved. Progress is recorded as the checks finish.
// The final summary is what makes a run eligible for a retest.

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// maxSummaryBytes limits the size of the saved summary. An unexpectedly large file cannot be
// loaded as a previous result.
const maxSummaryBytes = 64 << 10

var (
	// ErrRead signals that a saved result could not be opened or verified.
	ErrRead = errors.New("RUN_UNREADABLE")
	// ErrWrite signals that a local report could not be created or committed to disk.
	ErrWrite = errors.New("RUN_WRITE_FAILED")
	// runID accepts only the short identifier for a run, excluding paths and file names.
	runID = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// TaskResult describes one check using safe facts such as its outcome and duration. A page can
// show expected 200 and received 404 without a response body.
type TaskResult struct {
	// ID matches the name used by the plan so a person can find the failing check.
	ID string `json:"id"`
	// Required marks a check whose failure prevents a passing verdict.
	Required bool `json:"required"`
	// Kind identifies the task in newer plans, such as a build or sign-in.
	Kind string `json:"kind,omitempty"`
	// Browser names the selected browser for a page interaction.
	Browser string `json:"browser,omitempty"`
	// Steps is the number of planned actions and comparisons, including the final check.
	Steps int `json:"steps,omitempty"`
	// FailedStep counts from one. Step 3 of the greeting is the text comparison.
	FailedStep int `json:"failedStep,omitempty"`
	// Audit shows that this task asked for page checks, such as detecting missing labels.
	Audit bool `json:"audit,omitempty"`
	// Capture records that a screenshot was requested. Visual indicates saved image details.
	Capture bool `json:"capture,omitempty"`
	// Issues groups page findings by category without copying private page text.
	Issues []visual.Issue `json:"issues,omitempty"`
	// Visual provides the fingerprints and any pixel counts associated with a screenshot.
	Visual *visual.Result `json:"visual,omitempty"`
	// Rule compares the approved expectation with a safe label, for example "above the maximum".
	Rule *browser.Rule `json:"rule,omitempty"`
	// Workflow shows which visible results were confirmed, for example two of three.
	Workflow *browser.Workflow `json:"workflow,omitempty"`
	httpcheck.Result
}

// auditedVisit checks the common limits for rules and workflows. For example,
// a browser comparison cannot be attached to a screenshot or an API request.
func (t TaskResult) auditedVisit() bool {
	return t.Kind == "browser" && t.Audit && !t.Capture && t.Visual == nil &&
		browser.Supported(t.Browser) && t.Steps >= 1 && t.Steps <= 12 && t.Expected == 200 &&
		t.FailedStep >= 0 && t.FailedStep <= t.Steps && (t.Outcome == "PASS") == (t.Code == "")
}

// validWorkflow rejects impossible progress. When a click fails at step 2, the
// first screen must have passed and no later screen can count as confirmed.
func (t TaskResult) validWorkflow() bool {
	w := t.Workflow
	screenFailure := t.Code == "SCREEN_ERROR" || t.Code == "SCREEN_UNSETTLED"
	changed := t.Code == "REPLAY_TARGET_CHANGED"
	if w == nil {
		return !screenFailure && !changed
	}
	if t.Rule != nil || !t.auditedVisit() || w.Matched > 0 && t.Actual == 0 || len(w.Checkpoints) == 0 || w.Checkpoints[0] != 1 ||
		w.Checkpoints[len(w.Checkpoints)-1] != t.Steps || w.Matched < 0 || w.Matched > len(w.Checkpoints) {
		return false
	}
	before := 0
	for i, step := range w.Checkpoints {
		if i > 0 && step <= w.Checkpoints[i-1] {
			return false
		}
		if step < t.FailedStep {
			before++
		}
	}
	// A changed control blocks only an intervening action. The opening check
	// passed and the closing check cannot have run.
	if changed {
		return t.Required && t.Outcome == "BLOCKED" && t.Actual == 200 && len(w.Checkpoints) == 2 &&
			t.FailedStep > 1 && t.FailedStep < t.Steps && w.Matched == 1 && len(t.Issues) == 0
	}
	if t.Outcome == "PASS" {
		return t.Actual == 200 && t.FailedStep == 0 && w.Matched == len(w.Checkpoints) && len(t.Issues) == 0
	}
	// The page audit runs only after the final confirmation.
	if t.Code == "DOM_ISSUES" {
		return t.Outcome == "FAIL" && len(t.Issues) != 0 && t.Actual == 200 && t.FailedStep == 0 && w.Matched == len(w.Checkpoints)
	}
	if screenFailure || t.Code == "TEXT_MISMATCH" {
		if t.Outcome != "FAIL" || t.Actual != 200 || t.FailedStep == 0 ||
			t.Code != "SCREEN_ERROR" && !slices.Contains(w.Checkpoints, t.FailedStep) {
			return false
		}
	}
	return t.FailedStep == 0 || w.Matched == before
}

// validRule prevents a raw answer or an impossible comparison reaching evidence.
// A failed setup step may leave a rule unchecked. A pass must include a match.
func (t TaskResult) validRule() bool {
	r := t.Rule
	if r == nil {
		return true
	}
	if !r.Valid() || !t.auditedVisit() {
		return false
	}
	if r.Observed == "notChecked" {
		return t.Outcome != "PASS" && !(t.FailedStep == t.Steps && (t.Code == "TEXT_MISMATCH" || t.Code == "INPUT_MISMATCH" || t.Code == "VALIDITY_MISMATCH"))
	}
	if t.Actual != 200 {
		return false
	}
	if r.Matches() {
		// Page checks or late browser events can still fail after the field passed.
		return t.FailedStep == 0 && (t.Outcome != "FAIL" ||
			slices.Contains([]string{"DOM_ISSUES", "PAGE_EXCEPTION", "CONSOLE_ERROR", "ASSET_UNAVAILABLE"}, t.Code))
	}
	code := "VALIDITY_MISMATCH"
	if r.Expected == "approvedText" {
		code = "TEXT_MISMATCH"
	} else if r.Expected == "approvedValue" {
		code = "INPUT_MISMATCH"
	}
	return t.FailedStep == t.Steps && t.Outcome == "FAIL" && t.Code == code
}

// Report groups the individual results under one verdict. When a check is repeated the report
// can point back to its earlier run.
type Report struct {
	// RunID identifies this saved report. Use it to request a retest.
	RunID string `json:"runId,omitempty"`
	// RetestOf links a retest to the earlier saved report it used.
	RetestOf string `json:"retestOf,omitempty"`
	// Selected names the tasks a person chose to repeat, before adding prerequisites.
	Selected []string `json:"selected,omitempty"`
	// TotalTasks counts the full checklist even when only part of it was repeated.
	TotalTasks int `json:"totalTasks,omitempty"`
	// PlanID names the checklist that produced this report.
	PlanID string `json:"planId"`
	// Hash identifies the exact reviewed plan, including all expectations.
	Hash string `json:"sha256"`
	// Verdict summarizes the checks in scope. A pass makes no claim about other pages.
	Verdict string `json:"verdict"`
	// Results holds each recorded outcome in execution order.
	Results []TaskResult `json:"results"`
}

// validComparisons keeps each set of up to four visits together. A retest can
// select one workflow, but a rule and a workflow cannot share the same plan.
func (r Report) validComparisons() bool {
	rules, workflows := 0, 0
	for _, row := range r.Results {
		if row.Code == "REPLAY_TARGET_CHANGED" && r.TotalTasks != 1 {
			return false
		}
		if !row.validRule() || !row.validWorkflow() {
			return false
		}
		if row.Rule != nil {
			rules++
		}
		if row.Workflow != nil {
			workflows++
		}
	}
	return rules+workflows == 0 || (rules == len(r.Results) || workflows == len(r.Results)) && len(r.Results) <= r.TotalTasks && r.TotalTasks <= 4
}

// summary wraps the report with the file format version and an integrity check. This is the
// data the local viewer reads.
type summary struct {
	// SchemaVersion identifies the saved report format, separate from the plan version.
	SchemaVersion int `json:"schemaVersion"`
	// EngineVersion identifies the BrewQA program that ran the checks.
	EngineVersion string `json:"engineVersion"`
	// StartedAt and FinishedAt mark the beginning and end of the run.
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
	// Report contains the overall decision and the result of each task.
	Report Report `json:"report"`
	// Checksum helps detect a damaged or edited file. It cannot identify its author.
	Checksum string `json:"checksum,omitempty"`
}

// encode creates a repeatable representation and records a checksum. Changing a saved result
// later should make the checksum disagree.
// The checksum detects accidental edits, not authorship or approval.
func (s summary) encode() ([]byte, error) {
	s.Checksum = ""
	body, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	s.Checksum = hex.EncodeToString(sum[:])
	return json.Marshal(s)
}

// child opens exactly one real folder below its parent. A shortcut must never send a report to
// an unintended location.
// Pin every real directory separately, including the run directory. A link
// within the project must not redirect writes to another project subdirectory.
func child(parent *os.Root, name string, create, exclusive bool) (*os.Root, error) {
	if create {
		if err := parent.Mkdir(name, 0700); err != nil && (exclusive || !errors.Is(err, fs.ErrExist)) {
			return nil, err
		}
	}
	info, err := parent.Lstat(name)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, ErrRead
	}
	dir, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	actual, err := dir.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.Join(ErrRead, dir.Close())
	}
	return dir, nil
}

// runDir opens or creates the folder for one validated run identifier. A pasted path cannot
// select an arbitrary destination.
func runDir(root *os.Root, id string, create bool) (*os.Root, error) {
	return privateDir(root, "runs", id, create)
}

// privateDir pins each level of a fixed evidence area. For example, a link
// named recordings cannot direct a new file into another project.
func privateDir(root *os.Root, area, id string, create bool) (*os.Root, error) {
	if !runID.MatchString(id) {
		return nil, ErrRead
	}
	dir := root
	for _, name := range []string{".brewqa", area, id} {
		next, err := child(dir, name, create, name == id)
		if dir != root {
			err = errors.Join(err, dir.Close())
		}
		if err != nil {
			if next != nil {
				err = errors.Join(err, next.Close())
			}
			return nil, err
		}
		dir = next
	}
	return dir, nil
}

// Read accepts only our bounded, canonical v1 summary. Logs, partial files
// and the HTML view never serve as input to a retest.
//
// For example, an interrupted run may have progress entries but no finished summary. It cannot
// serve as a retest reference.
func Read(root *os.Root, id string) (Report, error) {
	dir, err := runDir(root, id, false)
	if err != nil {
		return Report{}, ErrRead
	}
	data, err := readEvidence(dir, "summary.json")
	if closeErr := dir.Close(); err != nil || closeErr != nil {
		return Report{}, ErrRead
	}
	var s summary
	if json.Unmarshal(data, &s) != nil || s.SchemaVersion != 1 || s.Report.RunID != id {
		return Report{}, ErrRead
	}
	if !s.Report.validComparisons() {
		return Report{}, ErrRead
	}
	expected, err := s.encode()
	if err != nil || !bytes.Equal(data, expected) {
		return Report{}, ErrRead
	}
	return s.Report, nil
}

// readEvidence loads only the final file within its size limit. For example,
// a temporary recording left by an interruption cannot be reviewed.
func readEvidence(dir *os.Root, name string) ([]byte, error) {
	info, err := dir.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSummaryBytes {
		return nil, ErrRead
	}
	f, err := dir.Open(name)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.Join(ErrRead, f.Close())
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSummaryBytes+1))
	if closeErr := f.Close(); err != nil || closeErr != nil || len(data) > maxSummaryBytes {
		return nil, ErrRead
	}
	return data, nil
}

// Writer keeps the destination and event order for one save operation. Two tests in a run
// should appear in their original order.
type Writer struct {
	dir      *os.Root
	id       string
	started  time.Time
	sequence int
	events   bytes.Buffer
}

// event records a single milestone. The log can show that a check completed even if the
// computer stopped before the report was ready.
type event struct {
	RunID    string      `json:"runId"`
	Sequence int         `json:"sequence"`
	Time     time.Time   `json:"time"`
	Type     string      `json:"type"`
	Hash     string      `json:"sha256,omitempty"`
	RetestOf string      `json:"retestOf,omitempty"`
	Result   *TaskResult `json:"result,omitempty"`
	Verdict  string      `json:"verdict,omitempty"`
}

// Begin creates a fresh private run directory and records the start of the check. A retest
// receives a new identifier so the original stays intact.
func Begin(root *os.Root, hash, retestOf string) (*Writer, error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, ErrWrite
	}
	id := hex.EncodeToString(nonce[:])
	dir, err := runDir(root, id, true)
	if err != nil {
		return nil, ErrWrite
	}
	w := &Writer{dir: dir, id: id, started: time.Now().UTC()}
	if err := w.appendEvent(event{Type: "started", Hash: hash, RetestOf: retestOf}); err != nil {
		return nil, errors.Join(err, w.Close())
	}
	return w, nil
}

// Close releases the directory after writing. A failure to release it is reported to the
// caller.
func (w *Writer) Close() error {
	if err := w.dir.Close(); err != nil {
		return ErrWrite
	}
	return nil
}

// Record adds the completed result of one task to the local log. A failed check is recorded
// just as a passed one is.
func (w *Writer) Record(result TaskResult) error {
	if !result.validRule() || !result.validWorkflow() {
		return ErrWrite
	}
	return w.appendEvent(event{Type: "result", Result: &result})
}

// appendEvent numbers the next event and publishes an updated log. An interruption must not
// leave half of the latest result visible.
// Replace the complete bounded log after each task. Even a hard stop leaves
// only complete JSON lines in the last published snapshot.
func (w *Writer) appendEvent(entry event) error {
	w.sequence++
	entry.RunID, entry.Sequence, entry.Time = w.id, w.sequence, time.Now().UTC()
	if err := json.NewEncoder(&w.events).Encode(entry); err != nil {
		return ErrWrite
	}
	return w.publish("events.jsonl", w.events.Bytes())
}

// Finish publishes the summary last. Only a finished run can be retested.
//
// The viewer can open the HTML report after the run, and the retest command reads the matching
// finished summary.
func (w *Writer) Finish(report *Report, version string) error {
	if !report.validComparisons() {
		return ErrWrite
	}
	report.RunID = w.id
	s := summary{SchemaVersion: 1, EngineVersion: version, StartedAt: w.started, FinishedAt: time.Now().UTC(), Report: *report}
	data, err := s.encode()
	if err != nil || len(data) > maxSummaryBytes {
		return ErrWrite
	}
	var html bytes.Buffer
	if err := page.Execute(&html, s); err != nil {
		return ErrWrite
	}
	if err := w.publish("report.html", html.Bytes()); err != nil {
		return err
	}
	if err := w.appendEvent(event{Type: "finished", Verdict: report.Verdict}); err != nil {
		return err
	}
	return w.publish("summary.json", data)
}

// publish writes a complete file under a temporary name before making the final name visible.
// Readers should never see a partly written report.
func (w *Writer) publish(name string, data []byte) error {
	tmp := name + ".tmp"
	file, err := w.dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return ErrWrite
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err != nil || closeErr != nil {
		return ErrWrite
	}
	if err := w.dir.Rename(tmp, name); err != nil {
		return ErrWrite
	}
	return nil
}
