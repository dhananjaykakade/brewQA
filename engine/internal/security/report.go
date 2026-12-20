// Package security reviews explicitly selected local files and isolated test
// observations. It never runs an application, sends requests or saves a report.
package security

import (
	"fmt"
	"strings"
)

// Verdict describes only the supplied evidence. For example, a clean bundle
// says nothing about the packages or routes that the operator left out.
type Verdict string

const (
	Checked    Verdict = "CHECKED"
	Review     Verdict = "REVIEW"
	Incomplete Verdict = "INCOMPLETE"
)

// Check uses a one-based file number in flag order. Only fixed messages, bounded
// counts and line numbers may reach the operator. A private filename, value,
// package name or parser error should never be copied into the report.
type Check struct {
	File     int     `json:"file"`
	Area     string  `json:"area"`
	Status   Verdict `json:"status"`
	Severity string  `json:"severity,omitempty"`
	Evidence string  `json:"evidence"`
	Fix      string  `json:"fix,omitempty"`
	Verify   string  `json:"verify,omitempty"`
}

// Report keeps unanswered questions visible even when every selected check
// completed. For example, an inventory alone leaves the audit unchecked.
type Report struct {
	Verdict        Verdict  `json:"verdict"`
	Scope          string   `json:"scope"`
	FilesRequested int      `json:"filesRequested"`
	Checks         []Check  `json:"checks"`
	Unchecked      []string `json:"unchecked"`
}

// add retains all findings. Missing evidence takes priority over a review
// warning so that a partial result can never count as complete.
func (r *Report) add(c Check) {
	r.Checks = append(r.Checks, c)
	if c.Status == Incomplete || c.Status == Review && r.Verdict == Checked {
		r.Verdict = c.Status
	}
}

// missing explains how to collect usable evidence without turning an unreadable
// file or an unexpected server error into a claim about a vulnerability.
func (r *Report) missing(file int, area, evidence, fix string) {
	r.add(Check{File: file, Area: area, Status: Incomplete, Severity: "unknown", Evidence: evidence, Fix: fix,
		Verify: "Repeat this review with the corrected evidence and confirm this check completes."})
}

// Text prints the same safe facts as JSON, with an action and a way to recheck
// each warning. File 2 means the second input, regardless of its type.
func (r Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Security evidence | %s | %d file(s) requested\n%s", r.Verdict, r.FilesRequested, r.Scope)
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "\nFile %d | %s | %s", c.File, c.Area, c.Status)
		if c.Severity != "" {
			fmt.Fprintf(&b, " | severity %s", c.Severity)
		}
		fmt.Fprintf(&b, "\n  %s", c.Evidence)
		if c.Fix != "" {
			fmt.Fprintf(&b, "\n  Next step: %s\n  Verify: %s", c.Fix, c.Verify)
		}
	}
	if len(r.Unchecked) > 0 {
		fmt.Fprintf(&b, "\nNot requested: %s", strings.Join(r.Unchecked, ", "))
	}
	return b.String()
}
