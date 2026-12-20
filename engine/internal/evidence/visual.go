package evidence

// A comparison needs the exact approved image from an earlier passing task. A similar-looking
// image from another run is not sufficient.

import (
	"errors"
	"image"
	"io"
	"os"

	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// errBaseline means the selected reference could not be trusted. The reviewer should check the
// earlier run and image fingerprint.
var errBaseline = errors.New("BASELINE_INVALID")

// Baseline matches the earlier plan, task, browser and file fingerprint before decoding the
// image. A failed task cannot establish the reference.
// Baselines are immutable inputs identified by run, task and exact PNG digest.
// No caller can provide a local image path. Only an earlier passing task is eligible.
func Baseline(root *os.Root, planID, taskID, browser string, s visual.Spec) (*image.RGBA, error) {
	if !s.Valid() || s.Mode != "compare" {
		return nil, errBaseline
	}
	prior, err := Read(root, s.BaselineRun)
	if err != nil || prior.PlanID != planID {
		return nil, errBaseline
	}
	matched := false
	for _, row := range prior.Results {
		if row.ID != taskID {
			continue
		}
		if matched || row.Kind != "browser" || row.Outcome != "PASS" || row.Visual == nil || row.Visual.SHA256 != s.SHA256 || row.Browser == "" || browser != "" && row.Browser != browser {
			return nil, errBaseline
		}
		matched = true
	}
	if !matched {
		return nil, errBaseline
	}
	dir, err := runDir(root, s.BaselineRun, false)
	if err != nil {
		return nil, errBaseline
	}
	data, readErr := readPNG(dir, "shot-"+s.SHA256+".png")
	if closeErr := dir.Close(); readErr != nil || closeErr != nil || visual.Digest(data) != s.SHA256 {
		return nil, errBaseline
	}
	img, err := visual.Decode(data)
	if err != nil {
		return nil, errBaseline
	}
	return img, nil
}

// readPNG reads an image file with a strict size limit. Linked files cannot be used in place of
// a saved screenshot.
func readPNG(dir *os.Root, name string) ([]byte, error) {
	info, err := dir.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > visual.MaxBytes {
		return nil, errBaseline
	}
	f, err := dir.Open(name)
	if err != nil {
		return nil, errBaseline
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.Join(errBaseline, f.Close())
	}
	data, err := io.ReadAll(io.LimitReader(f, visual.MaxBytes+1))
	if closeErr := f.Close(); err != nil || closeErr != nil || len(data) > visual.MaxBytes {
		return nil, errBaseline
	}
	return data, nil
}

// Images saves the current screenshot and any difference image under names derived from their
// contents. A capture without a comparison needs only one file.
func (w *Writer) Images(shot, diff []byte) error {
	if w == nil || len(shot) == 0 || len(shot) > visual.MaxBytes || len(diff) > visual.MaxBytes {
		return ErrWrite
	}
	if err := w.publish("shot-"+visual.Digest(shot)+".png", shot); err != nil {
		return err
	}
	if len(diff) > 0 {
		return w.publish("diff-"+visual.Digest(diff)+".png", diff)
	}
	return nil
}
