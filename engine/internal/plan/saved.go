package plan

import (
	"os"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
)

// ReadSaved compares an existing local summary with the exact plan that
// produced it. For example, a changed price expectation invalidates the
// comparison. Only the named plan, summary and optional recording are read.
// No executable, visual baseline, network client or test session is needed.
func ReadSaved(root *os.Root, file, id, recording string) (evidence.Report, error) {
	data, err := readFile(root, file)
	if err != nil {
		return evidence.Report{}, err
	}
	review, err := parse(data)
	if err != nil {
		return evidence.Report{}, err
	}
	var browserID string
	if recording != "" || review.Plan.SchemaVersion == "1.8" {
		preview, _, err := expandRecording(root, &review, recording)
		if err != nil {
			return evidence.Report{}, err
		}
		browserID = preview.Browser
	}
	r, err := evidence.Read(root, id)
	if err != nil || (r.RetestOf == "" && len(r.Selected) != 0) || r.RetestOf == id {
		return evidence.Report{}, evidence.ErrRead
	}
	tasks := make(map[string]Task, len(review.Plan.Tasks))
	for _, task := range review.Plan.Tasks {
		tasks[task.ID] = task
	}
	for _, row := range r.Results {
		if tasks[row.ID].Kind == "browser" {
			if !browser.Supported(row.Browser) {
				return evidence.Report{}, evidence.ErrRead
			}
			if browserID == "" {
				browserID = row.Browser
			}
		}
		if !consistentResult(row) {
			return evidence.Report{}, evidence.ErrRead
		}
	}
	if _, err := matchSaved(r, review, tasks, browserID); err != nil {
		return evidence.Report{}, err
	}
	return r, nil
}

// consistentResult rejects contradictions even in a file with a matching
// checksum. For example, a failed build cannot be counted as a successful one.
func consistentResult(row evidence.TaskResult) bool {
	if row.DurationMS < 0 || row.FailedStep < 0 || row.FailedStep > row.Steps {
		return false
	}
	switch row.Outcome {
	case "PASS":
		if row.Code != "" || row.FailedStep != 0 || len(row.Issues) != 0 {
			return false
		}
		if row.Kind == "build" {
			return row.ExitCode != nil && *row.ExitCode == 0 && row.Actual == 0
		}
		return row.ExitCode == nil && row.Expected == row.Actual && row.Actual >= 200
	case "FAIL", "ERROR", "BLOCKED", "SKIPPED":
		return row.Code != ""
	default:
		return false
	}
}
