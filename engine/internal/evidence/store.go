// Package evidence stores local run records. Only the fields in Report may
// cross this boundary. In particular a request URL, plan or response cannot.
package evidence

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
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

const maxSummaryBytes = 64 << 10

var (
	ErrRead  = errors.New("RUN_UNREADABLE")
	ErrWrite = errors.New("RUN_WRITE_FAILED")
	runID    = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

type TaskResult struct {
	ID         string         `json:"id"`
	Required   bool           `json:"required"`
	Kind       string         `json:"kind,omitempty"`
	Browser    string         `json:"browser,omitempty"`
	Steps      int            `json:"steps,omitempty"`
	FailedStep int            `json:"failedStep,omitempty"`
	Audit      bool           `json:"audit,omitempty"`
	Capture    bool           `json:"capture,omitempty"`
	Issues     []visual.Issue `json:"issues,omitempty"`
	Visual     *visual.Result `json:"visual,omitempty"`
	httpcheck.Result
}

type Report struct {
	RunID      string       `json:"runId,omitempty"`
	RetestOf   string       `json:"retestOf,omitempty"`
	Selected   []string     `json:"selected,omitempty"`
	TotalTasks int          `json:"totalTasks,omitempty"`
	PlanID     string       `json:"planId"`
	Hash       string       `json:"sha256"`
	Verdict    string       `json:"verdict"`
	Results    []TaskResult `json:"results"`
}

type summary struct {
	SchemaVersion int       `json:"schemaVersion"`
	EngineVersion string    `json:"engineVersion"`
	StartedAt     time.Time `json:"startedAt"`
	FinishedAt    time.Time `json:"finishedAt"`
	Report        Report    `json:"report"`
	Checksum      string    `json:"checksum,omitempty"`
}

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

func runDir(root *os.Root, id string, create bool) (*os.Root, error) {
	if !runID.MatchString(id) {
		return nil, ErrRead
	}
	dir := root
	for _, name := range []string{".brewqa", "runs", id} {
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
func Read(root *os.Root, id string) (Report, error) {
	dir, err := runDir(root, id, false)
	if err != nil {
		return Report{}, ErrRead
	}
	data, err := readSummary(dir)
	if closeErr := dir.Close(); err != nil || closeErr != nil {
		return Report{}, ErrRead
	}
	var s summary
	if json.Unmarshal(data, &s) != nil || s.SchemaVersion != 1 || s.Report.RunID != id {
		return Report{}, ErrRead
	}
	expected, err := s.encode()
	if err != nil || !bytes.Equal(data, expected) {
		return Report{}, ErrRead
	}
	return s.Report, nil
}

func readSummary(dir *os.Root) ([]byte, error) {
	const name = "summary.json"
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

type Writer struct {
	dir      *os.Root
	id       string
	started  time.Time
	sequence int
	events   bytes.Buffer
}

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

func (w *Writer) Close() error {
	if err := w.dir.Close(); err != nil {
		return ErrWrite
	}
	return nil
}

func (w *Writer) Record(result TaskResult) error {
	return w.appendEvent(event{Type: "result", Result: &result})
}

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
func (w *Writer) Finish(report *Report, version string) error {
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
