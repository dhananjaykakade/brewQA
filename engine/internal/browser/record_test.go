package browser

import (
	"strings"
	"testing"
)

// TestReplayRequiresGuard checks that a partial recording cannot skip the
// comparison on its last action. No browser should start for these examples.
func TestReplayRequiresGuard(t *testing.T) {
	start, finish := "Regular", "Decaf"
	before := Step{Action: "expectText", TestID: "drink", Value: &start}
	after := Step{Action: "expectText", TestID: "drink", Value: &finish}
	click := Step{Action: "click", TestID: "decaf"}
	pin := Gesture{Choice: 1, Stamp: strings.Repeat("a", 64)}
	steps := []Step{before, click, after}
	o := &Observation{Audit: true, Journey: true, ErrorTestID: "problem", Replay: []Gesture{pin}}
	if !validReplay(o, steps) {
		t.Fatal("complete recording refused")
	}
	for _, tc := range []struct {
		actions []Gesture
		steps   []Step
	}{
		{[]Gesture{}, steps},
		{[]Gesture{{Choice: 1}}, steps},
		{[]Gesture{pin}, []Step{before, click, click, after}},
		{[]Gesture{pin, pin}, []Step{before, click, click, after}},
		{[]Gesture{pin}, []Step{before, {Action: "submit", TestID: "send"}, after}},
		{[]Gesture{pin}, []Step{before, {Action: "follow", TestID: "next"}, after}},
	} {
		o.Replay = tc.actions
		result, step := Observe(t.Context(), "chrome", "http://127.0.0.1:4173", "/", nil, tc.steps, o)
		if result.Outcome != "BLOCKED" || result.Code != "BROWSER_SCOPE_DENIED" || step != 0 {
			t.Fatal("unexpected replay", result.Code, step)
		}
	}
}

// TestRecordEndsBeforeLaunch keeps the user's choice explicit. A valid menu
// with no one to choose a number must never silently run the first option.
func TestRecordEndsBeforeLaunch(t *testing.T) {
	title := "Menu"
	check := Step{Action: "expectText", TestID: "title", Value: &title}
	checks := []Step{check, check}
	menu := []Choice{{Label: "Add milk", Step: Step{Action: "click", TestID: "milk"}}}
	const target = "http://127.0.0.1:4173"
	if !ValidMenu(target, "/", nil, "error", checks, menu) {
		t.Fatal("expected a valid menu")
	}
	actions, err := Record(t.Context(), "chrome", target, "/", nil, "error", checks, menu, nil)
	if err == nil || err.Error() != "RECORDING_SCOPE_DENIED" || len(actions) != 0 {
		t.Fatal("ran without a picker")
	}
}
