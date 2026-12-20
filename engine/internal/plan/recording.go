package plan

import (
	"context"
	"errors"
	"os"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
)

// ReplayReview is an offline description. A tester sees, for example, that
// choice 2 came first. Only aliases from the local menu accompany the numbers.
// Values, test IDs and browser fingerprints are deliberately absent.
type ReplayReview struct {
	// ID locates the saved visit. The user still needs the full Hash to replay it.
	ID string `json:"id"`
	// Browser, Target and Path identify the original browser and local page.
	Browser string `json:"browser"`
	Target  string `json:"target"`
	Path    string `json:"path"`
	// PlanHash identifies the reviewed menu, including its original sample values.
	PlanHash string `json:"planSHA256"`
	// Actions lists only the choices made, for example milk before decaf.
	Actions []browser.Option `json:"actions"`
	// Hash identifies this exact recording and is separate from the menu approval.
	Hash string `json:"sha256"`
}

// Record approves a menu for one interactive visit. The resulting short ID
// locates the recording for review. Neither the ID nor this approval can run it.
func Record(ctx context.Context, req Request, pick browser.Pick) (string, error) {
	if req.Approved == "" || req.Target == "" || !req.Save {
		return "", errors.New("RECORDING_APPROVAL_REQUIRED")
	}
	root, err := os.OpenRoot(req.Root)
	if err != nil {
		return "", errInput
	}
	id, err := recordRoot(ctx, root, req, pick)
	if closeErr := root.Close(); closeErr != nil {
		return "", errors.New("ROOT_CLOSE_ERROR")
	}
	return id, err
}

// recordRoot keeps the chosen folder open from preview verification to the
// final save. A failed closing check, for example, leaves no usable recording.
func recordRoot(ctx context.Context, root *os.Root, req Request, pick browser.Pick) (string, error) {
	review, err := LoadRoot(root, req.File)
	if err != nil {
		return "", err
	}
	if review.Hash != req.Approved || review.Plan.Target != req.Target {
		return "", errors.New("APPROVAL_MISMATCH")
	}
	if review.Plan.SchemaVersion != "1.8" || req.Profile != "americano" || !browser.Supported(req.Browser) || req.Recording != "" {
		return "", errors.New("RECORDING_SCOPE_DENIED")
	}
	t := review.Plan.Tasks[0]
	actions, err := browser.Record(ctx, req.Browser, req.Target, t.Path, t.Assets, t.ErrorTestID, t.Steps, t.Choices, pick)
	if err != nil {
		return "", err
	}
	if ctx.Err() != nil {
		return "", errors.New("RECORDING_CANCELLED")
	}
	return evidence.SaveRecording(root, review.Hash, req.Browser, actions)
}

// ReviewReplay reads the chosen recording without contacting the app. The
// human can compare the action order with the menu before approving a replay.
func ReviewReplay(dir, file, id string) (ReplayReview, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return ReplayReview{}, errInput
	}
	menu, err := LoadRoot(root, file)
	var preview ReplayReview
	if err == nil {
		preview, _, err = expandRecording(root, &menu, id)
	}
	if closeErr := root.Close(); closeErr != nil {
		return ReplayReview{}, errors.New("ROOT_CLOSE_ERROR")
	}
	return preview, err
}

// expandRecording binds the original menu to its recorded choices. A recording
// can supply numbers and guards only. Every action and both expected results
// come from the freshly validated plan, even for a targeted retest.
func expandRecording(root *os.Root, menu *Review, id string) (ReplayReview, []browser.Gesture, error) {
	if menu.Plan.SchemaVersion != "1.8" || id == "" {
		return ReplayReview{}, nil, errors.New("RECORDING_REQUIRED")
	}
	recording, hash, err := evidence.ReadRecording(root, id)
	if err != nil {
		return ReplayReview{}, nil, err
	}
	t := &menu.Plan.Tasks[0]
	if recording.PlanHash != menu.Hash || !browser.ValidGestures(recording.Actions, len(t.Choices)) {
		return ReplayReview{}, nil, errors.New("RECORDING_PLAN_MISMATCH")
	}
	preview := ReplayReview{ID: id, Browser: recording.Browser, Target: menu.Plan.Target, Path: t.Path, PlanHash: menu.Hash, Hash: hash}
	steps := []browser.Step{t.Steps[0]}
	for _, g := range recording.Actions {
		choice := t.Choices[g.Choice-1]
		steps = append(steps, choice.Step)
		preview.Actions = append(preview.Actions, browser.Option{Number: g.Choice, Label: choice.Label, Action: choice.Action})
	}
	t.Steps = append(steps, t.Steps[1])
	menu.Hash = hash
	return preview, recording.Actions, nil
}
