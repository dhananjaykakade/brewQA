package browser

import "strings"

// Workflow records where the owner expected visible results and how many matched.
// For example, [1, 3, 5] with two matches means the opening screen and the result
// at step 3 were confirmed. Neither the page text nor the selectors leave the browser check.
type Workflow struct {
	// Checkpoints lists the one-based expectText steps in the approved order.
	Checkpoints []int `json:"checkpoints"`
	// Matched counts consecutive confirmations, including any before a failed click.
	Matched int `json:"matched"`
}

// NewWorkflow requires a distinct failure marker and visible results at both ends.
// A single heading can check a landing page. A longer visit might check the menu,
// follow a link and verify the new order total. ValidFormScope checks the other steps.
func NewWorkflow(errorTestID string, steps []Step) *Workflow {
	if !testID.MatchString(errorTestID) || len(steps) == 0 || len(steps) > 12 ||
		steps[0].Action != "expectText" || steps[len(steps)-1].Action != "expectText" {
		return nil
	}
	w := &Workflow{}
	for i, step := range steps {
		if step.TestID == errorTestID {
			return nil
		}
		if step.Action == "expectText" {
			// The browser trims surrounding whitespace before comparing rendered text.
			if step.Value == nil || !literal.MatchString(*step.Value) || strings.TrimSpace(*step.Value) != *step.Value {
				return nil
			}
			w.Checkpoints = append(w.Checkpoints, i+1)
		}
	}
	return w
}
