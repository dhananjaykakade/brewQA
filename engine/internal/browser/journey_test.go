package browser

import (
	"slices"
	"testing"
)

// TestAnonymousChanges tracks controls, not positions or totals. A swapped order does
// not mean two fields disappeared. A replacement with the same type is still new.
func TestAnonymousChanges(t *testing.T) {
	a, b := Field{ID: 1, Kind: "text"}, Field{ID: 2, Kind: "email"}
	before := FormInventory{Fields: []Field{a, b}}
	before.compare(nil, 0, "")
	a.Required = true
	next := FormInventory{Fields: []Field{b, a}}
	next.compare(&before, 1, "select")
	c := next.Changes[1]
	if len(c.Added) != 0 || len(c.Removed) != 0 || !slices.Equal(c.Changed, []Field{a}) {
		t.Fatal(c)
	}
	b.ID = 3
	after := FormInventory{Fields: []Field{b, a}}
	after.compare(&next, 2, "click")
	c = after.Changes[2]
	if !slices.Equal(c.Added, []Field{b}) || !slices.Equal(c.Removed, []int{2}) || len(c.Changed) != 0 {
		t.Fatal(c)
	}
	page := FormInventory{Fields: []Field{{ID: 1, Kind: "text"}}}
	page.compare(&after, 3, "follow")
	if c = page.Changes[3]; !c.NewPage || len(c.Added) != 1 || len(c.Removed) != 0 || len(c.Changed) != 0 {
		t.Fatal(c)
	}
}

// TestRevisedExample treats identical advice as unchanged, but reports a shorter name
// if an answer on the previous screen reduced the maximum number of characters.
func TestRevisedExample(t *testing.T) {
	history := FormInventory{Fields: []Field{{ID: 1, Kind: "text", Suggestion: &Suggestion{Value: "Sam Taylor"}}}}
	for step, value := range []string{"Sam Taylor", "Sam"} {
		next := FormInventory{Fields: []Field{{ID: 1, Kind: "text", Suggestion: &Suggestion{Value: value}}}}
		next.compare(&history, step+1, "select")
		if len(next.Changes[step].Changed) != step {
			t.Fatal("wrong change count for", value)
		}
		history = next
	}
}

// TestIncompleteChanges protects against invented transitions when a large page cuts off
// the field list. A field just beyond the 256th position might still be on screen.
func TestIncompleteChanges(t *testing.T) {
	small := FormInventory{Fields: []Field{{ID: 1, Kind: "text"}}}
	large := FormInventory{Fields: make([]Field, 256), Omitted: 11}
	for i := range large.Fields {
		large.Fields[i] = Field{ID: i + 1, Kind: "text"}
	}
	if !large.valid(false, true) {
		t.Fatal("valid large snapshot rejected")
	}
	large.compare(&small, 1, "click")
	small.compare(&large, 2, "click")
	for _, change := range small.Changes {
		if !change.Partial || len(change.Removed) != 0 || len(change.Added) != 0 {
			t.Fatal("inferred a change without complete data")
		}
	}
	for _, id := range []int{0, -1, 1, 3329} {
		invalid := FormInventory{Fields: []Field{{ID: 1, Kind: "text"}, {ID: id, Kind: "email"}}}
		if invalid.valid(false, true) {
			t.Fatal("accepted an invalid field number", id)
		}
	}
}

// TestFormActionsNeedScope checks the engine boundary even when a caller bypasses the CLI.
// A 1.2 visit may not gain a submit action, even when a form would be valid.
func TestFormActionsNeedScope(t *testing.T) {
	const target = "http://127.0.0.1:4173"
	steps := []Step{{Action: "submit", TestID: "send"}, {Action: "expectVisible", TestID: "answer"}}
	if Valid(target, "/", nil, steps) || !ValidFormScope(target, "/", nil, steps) || ValidFormScope(target, "/", nil, nil) {
		t.Fatal("wrong version or empty form allowed")
	}
	for _, o := range []*Observation{nil, {Audit: true, AllowSubmit: true}, {Journey: true, Audit: true}, {Journey: true, AllowSubmit: true}, {Journey: true, Audit: true, AllowSubmit: true, Capture: true}} {
		result, _ := Observe(t.Context(), "chrome", target, "/", nil, steps, o)
		if result.Code != "BROWSER_SCOPE_DENIED" {
			t.Fatal(result)
		}
	}
}
