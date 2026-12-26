package evidence

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"regexp"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
)

// Recording contains no executable instructions. For example, choice 2 can
// mean Add milk only when interpreted against the original reviewed menu.
type Recording struct {
	// SchemaVersion describes this file, independently of the menu version.
	SchemaVersion int `json:"schemaVersion"`
	// Nonce makes two identical visits independent without saving a user or path.
	Nonce string `json:"nonce"`
	// PlanHash binds the choices to the same menu, including the expected results.
	PlanHash string `json:"planSHA256"`
	// Browser is the approved browser name, for example chrome.
	Browser string `json:"browser"`
	// Actions keeps the exact order without copying field names or values.
	Actions []browser.Gesture `json:"actions"`
}

// errRecording covers damaged recordings without exposing a local file name.
var errRecording = errors.New("RECORDING_INVALID")

// planDigest accepts a full approval hash, never an abbreviated commit or arbitrary text.
var planDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

// encode checks the redacted fields and binds their order to one digest. The
// first 32 characters locate the recording. Only the full hash approves replay.
func (r Recording) encode() ([]byte, string, error) {
	if r.SchemaVersion != 1 || !runID.MatchString(r.Nonce) || !planDigest.MatchString(r.PlanHash) ||
		!browser.Supported(r.Browser) || !browser.ValidGestures(r.Actions, 10) {
		return nil, "", errRecording
	}
	data, err := json.Marshal(r)
	if err != nil {
		return nil, "", errRecording
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

// SaveRecording publishes only a finished, successful visit. Like a report,
// it gets its own private folder. A second visit cannot replace the first one.
func SaveRecording(root *os.Root, planHash, name string, actions []browser.Gesture) (string, error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", ErrWrite
	}
	r := Recording{SchemaVersion: 1, Nonce: hex.EncodeToString(nonce[:]), PlanHash: planHash, Browser: name, Actions: actions}
	data, hash, err := r.encode()
	if err != nil {
		return "", err
	}
	id := hash[:32]
	dir, err := privateDir(root, "recordings", id, true)
	if err != nil {
		return "", ErrWrite
	}
	w := Writer{dir: dir}
	err = w.publish("recording.json", data)
	if closeErr := w.Close(); err != nil || closeErr != nil {
		return "", ErrWrite
	}
	return id, nil
}

// ReadRecording checks exact bytes before review and again before replay. An
// edited action, extra field or link in place of a file invalidates the visit.
func ReadRecording(root *os.Root, id string) (Recording, string, error) {
	dir, err := privateDir(root, "recordings", id, false)
	if err != nil {
		return Recording{}, "", errRecording
	}
	data, err := readEvidence(dir, "recording.json")
	if closeErr := dir.Close(); err != nil || closeErr != nil {
		return Recording{}, "", errRecording
	}
	var r Recording
	if json.Unmarshal(data, &r) != nil {
		return Recording{}, "", errRecording
	}
	want, hash, err := r.encode()
	if err != nil || !bytes.Equal(data, want) || hash[:32] != id {
		return Recording{}, "", errRecording
	}
	return r, hash, nil
}
