package browser

import (
	"slices"
	"testing"
)

// TestWorkflowScope prevents a plan from gaining permission by naming a panel.
// For example, a check with a submit button must still have its own operator grant.
func TestWorkflowScope(t *testing.T) {
	const target = "http://127.0.0.1:4173"
	start, end := "Order", "Receipt"
	steps := []Step{{Action: "expectText", TestID: "title", Value: &start}, {Action: "submit", TestID: "buy"}, {Action: "expectText", TestID: "title", Value: &end}}
	w := NewWorkflow("problem", steps)
	if w == nil || !slices.Equal(w.Checkpoints, []int{1, 3}) || w.Matched != 0 {
		t.Fatal("unexpected progress", w)
	}
	for _, o := range []*Observation{
		{Audit: true, ErrorTestID: "problem", AllowSubmit: true},
		{Journey: true, ErrorTestID: "problem", AllowSubmit: true},
		{Journey: true, Audit: true, ErrorTestID: "problem"},
		{Journey: true, Audit: true, ErrorTestID: "buy", AllowSubmit: true},
		{Journey: true, Audit: true, ErrorTestID: "problem", AllowSubmit: true, Capture: true},
		{Journey: true, Audit: true, ErrorTestID: "problem", AllowSubmit: true, Rule: NewRule("valid", steps)},
	} {
		o.Matched = 1
		result, _ := Observe(t.Context(), "chrome", target, "/", nil, steps, o)
		if result.Code != "BROWSER_SCOPE_DENIED" || o.Matched != 0 {
			t.Fatal(result)
		}
	}
}
