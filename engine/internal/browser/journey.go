package browser

import "reflect"

// FormChange records what was visible after a step, never the answers. For example,
// two screens can each show one field while Next replaces a name box with an email box.
type FormChange struct {
	// Step is zero for the opening screen. Other numbers match the reviewed plan.
	Step int `json:"step"`
	// Action is the fixed plan action, for example click. The element name stays private.
	Action string `json:"action,omitempty"`
	// Visible counts all visible fields, including those over the inventory limit.
	Visible int `json:"visible"`
	// Hidden counts controls outside the visible part of this step, such as a closed section.
	Hidden int `json:"hidden"`
	// Omitted counts extra visible controls after the first 256. Review them separately.
	Omitted int `json:"omitted"`
	// NewPage resets the comparison after following a link. IDs belong to one page.
	NewPage bool `json:"newPage,omitempty"`
	// Partial means either screen exceeded the limit. Missing fields cannot be inferred.
	Partial bool `json:"partial,omitempty"`
	// Added includes fields that reappeared, for example when the user went Back.
	Added []Field `json:"added,omitempty"`
	// Removed lists numbers that left view, whether they were hidden or removed.
	Removed []int `json:"removed,omitempty"`
	// Changed describes controls whose properties changed, such as a newly required email.
	Changed []Field `json:"changed,omitempty"`
}

// compare follows the actual controls instead of their positions. Inserting a line before
// another one should not imply that the original line disappeared. A remounted input is new.
func (f *FormInventory) compare(previous *FormInventory, step int, action string) {
	change := FormChange{Step: step, Action: action, Visible: len(f.Fields) + f.Omitted, Hidden: f.Hidden, Omitted: f.Omitted, NewPage: action == "follow"}
	if previous != nil {
		f.Changes = previous.Changes
	}
	switch {
	case f.Omitted > 0 || previous != nil && previous.Omitted > 0 && !change.NewPage:
		change.Partial = true
	case previous == nil || change.NewPage:
		change.Added = f.Fields
	default:
		before := make(map[int]Field, len(previous.Fields))
		for _, field := range previous.Fields {
			before[field.ID] = field
		}
		for _, field := range f.Fields {
			old, found := before[field.ID]
			if !found {
				change.Added = append(change.Added, field)
				continue
			}
			delete(before, field.ID)
			// Compare the actual advice, not its new pointer. A tighter limit can make
			// an example stop fitting even if the field is still marked constrained.
			if !reflect.DeepEqual(old, field) {
				change.Changed = append(change.Changed, field)
			}
		}
		for _, field := range previous.Fields {
			if _, gone := before[field.ID]; gone {
				change.Removed = append(change.Removed, field.ID)
			}
		}
	}
	f.Changes = append(f.Changes, change)
}
