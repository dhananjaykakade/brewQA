package browser

import "testing"

// TestRuleExpectations checks that every rule ends in a real comparison.
// A visibility check alone cannot prove that the field rejected a bad answer.
func TestRuleExpectations(t *testing.T) {
	for _, tc := range []struct{ kind, action, value, want string }{
		{"valid", "expectValidity", "valid", "valid"},
		{"invalid", "expectValidity", "valid", ""},
		{"valid", "expectValidity", "invalid", ""},
		{"invalid", "expectValidity", "valueMissing", "valueMissing"},
		{"boundary", "expectValidity", "rangeUnderflow", "rangeUnderflow"},
		{"boundary", "expectValidity", "approvedText", ""},
		{"boundary", "expectValue", "private", "approvedValue"},
		{"invalid", "expectText", "private", "approvedText"},
		{"invalid", "expectRequired", "true", ""},
		{"other", "expectValidity", "invalid", ""},
	} {
		r := NewRule(tc.kind, []Step{{Action: tc.action, Value: &tc.value}})
		if tc.want == "" {
			if r != nil {
				t.Fatal("accepted", tc)
			}
		} else if r == nil || r.Expected != tc.want || r.Observed != "notChecked" || r.Matches() {
			t.Fatal("lost expectation or claimed a result before running", tc)
		}
	}
	for _, steps := range [][]Step{nil, {{Action: "expectText"}}, {{Action: "expectVisible"}}} {
		if NewRule("valid", steps) != nil {
			t.Fatal("no final comparison", steps)
		}
	}
}

// TestRuleReasons keeps general errors distinct from specific causes. An
// invalid email satisfies a general rejection and cannot prove a quantity limit.
func TestRuleReasons(t *testing.T) {
	for _, signal := range []string{"valueMissing", "typeMismatch", "patternMismatch", "tooShort", "tooLong",
		"rangeUnderflow", "rangeOverflow", "stepMismatch", "badInput", "customError", "ariaInvalid"} {
		r := Rule{Case: "invalid", Expected: "invalid", Observed: signal}
		if !r.Valid() || !r.Matches() || r.ObservedLabel() == "" {
			t.Fatal(signal)
		}
		r.Expected = "rangeOverflow"
		if !r.Valid() || r.Matches() != (signal == "rangeOverflow") {
			t.Fatal("wrong cause", signal)
		}
	}
	for _, r := range []Rule{
		{Case: "invalid", Expected: "invalid", Observed: "private"},
		{Case: "valid", Expected: "approvedText", Observed: "approvedValue"},
		{Case: "boundary", Expected: "approvedValue", Observed: "ariaInvalid"},
		{Case: "valid", Expected: "valid", Observed: "invalid"},
		{Case: "boundary", Expected: "notChecked", Observed: "notChecked"},
	} {
		if r.Valid() {
			t.Fatal("unexpected evidence", r)
		}
	}
}
