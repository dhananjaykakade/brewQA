package browser

// Rule describes one approved example without retaining page text or answers.
// For example, an odd group size can fail the step rule exactly as expected.
type Rule struct {
	// Case distinguishes an ordinary example, an invalid one and a limit.
	Case string `json:"case"`
	// Expected identifies the comparison in the final approved step.
	Expected string `json:"expected"`
	// Observed names the result, such as rangeOverflow. An earlier failure leaves notChecked.
	Observed string `json:"observed"`
}

// nativeReason recognizes only the browser's standard error flags. For example,
// stepMismatch means the answer lies between permitted increments.
// See https://developer.mozilla.org/en-US/docs/Web/API/ValidityState
func nativeReason(s string) bool {
	switch s {
	case "valueMissing", "typeMismatch", "patternMismatch", "tooShort", "tooLong", "rangeUnderflow", "rangeOverflow", "stepMismatch", "badInput", "customError":
		return true
	}
	return false
}

// NewRule derives a safe expectation from the last step. A click cannot prove
// that a total changed. An invalid example cannot ask for a valid field.
// A boundary can go either way, since an owner can exclude the exact limit.
func NewRule(kind string, steps []Step) *Rule {
	if kind == "" || len(steps) == 0 {
		return nil
	}
	final := steps[len(steps)-1]
	if final.Value == nil {
		return nil
	}
	r := Rule{Case: kind, Observed: "notChecked"}
	switch final.Action {
	case "expectValidity":
		r.Expected = *final.Value
		if r.Expected != "valid" && r.Expected != "invalid" && !nativeReason(r.Expected) {
			return nil
		}
	case "expectText":
		r.Expected = "approvedText"
	case "expectValue":
		r.Expected = "approvedValue"
	default:
		return nil
	}
	if !r.Valid() {
		return nil
	}
	return &r
}

// Valid restricts both sides to compatible, public labels. For example, a
// missing price may leave a text comparison unchecked but can never report
// a percentage, page message or field value from the app.
func (r Rule) Valid() bool {
	if r.Case != "valid" && r.Case != "invalid" && r.Case != "boundary" {
		return false
	}
	unchecked := r.Observed == "notChecked"
	switch r.Expected {
	case "approvedText":
		return unchecked || r.Observed == "approvedText" || r.Observed == "differentText"
	case "approvedValue":
		return unchecked || r.Observed == "approvedValue" || r.Observed == "differentValue"
	}
	if r.Expected != "valid" && r.Expected != "invalid" && !nativeReason(r.Expected) {
		return false
	}
	if r.Case == "valid" && r.Expected != "valid" || r.Case == "invalid" && r.Expected == "valid" {
		return false
	}
	return unchecked || r.Observed == "valid" || r.Observed == "ariaInvalid" || nativeReason(r.Observed)
}

// Matches compares a verified observation with the approved result. A general
// invalid check accepts an app error, while a specific stepMismatch needs that flag.
func (r Rule) Matches() bool {
	return r.Observed == r.Expected || r.Expected == "invalid" && (nativeReason(r.Observed) || r.Observed == "ariaInvalid")
}

// compareRule uses the same wait as any other step. Only its final reading
// counts. For example, a missing control cannot prove that the app rejected input.
func (p *page) compareRule(step Step, rule *Rule) error {
	pos, err := p.wait(step, "locate")
	if pos.State != "ready" && pos.State != "validity" && pos.State != "text" && pos.State != "input" {
		return err
	}
	result := *rule
	result.Observed = pos.Observed
	if !result.Valid() || result.Observed == "notChecked" || result.Matches() != (err == nil) {
		return errProtocol
	}
	*rule = result
	return err
}

// ExpectedLabel explains what the owner wanted. The plan itself contains
// the exact text or value, for example a calculated invoice total.
func (r Rule) ExpectedLabel() string {
	return ruleLabels[r.Expected]
}

// ObservedLabel explains what actually happened without revealing any answer.
func (r Rule) ObservedLabel() string {
	if r.Observed == "approvedText" {
		return "Text matched"
	}
	if r.Observed == "approvedValue" {
		return "Value matched"
	}
	return ruleLabels[r.Observed]
}

// ruleLabels supplies the same short explanations in the terminal and offline report.
var ruleLabels = map[string]string{
	"valid": "No field error", "invalid": "A field error",
	"valueMissing": "Required answer missing", "typeMismatch": "Wrong answer type",
	"patternMismatch": "Wrong format", "tooShort": "Too short", "tooLong": "Too long",
	"rangeUnderflow": "Below the minimum", "rangeOverflow": "Above the maximum",
	"stepMismatch": "Between allowed values", "badInput": "Unreadable answer",
	"customError": "Custom validation error", "ariaInvalid": "App marked the field invalid",
	"approvedText": "Text from the plan", "differentText": "Different text",
	"approvedValue": "Value from the plan", "differentValue": "Different value",
	"notChecked": "Not checked",
}
