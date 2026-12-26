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

// InputKinds is the common checklist for both commands. For example, a
// package manifest and an audit report answer two different questions.
func InputKinds() []string {
	return []string{"source", "bundle", "manifest", "audit", "controls"}
}

// NextInput describes what can fill an unrequested category. For example,
// counting packages leaves the advisory report as a separate next step.
func NextInput(kind string) string {
	return map[string]string{
		"source":   "Select an approved source file with --source.",
		"bundle":   "Select a browser asset from this build with --bundle.",
		"manifest": "Name the app's package.json with --manifest to count declared dependencies.",
		"audit":    "Provide an npm audit v2 report or a verified pnpm summary for this build with --audit.",
		"controls": "Supply isolated results with --controls and the expected allowance with --limit. Use --access admin for an administrator-only operation.",
	}[kind]
}

// Coverage tracks the five kinds of evidence, never a percentage of app
// security. For example, a partial access check can also carry a warning.
type Coverage struct {
	Total        int `json:"total"`
	Evaluated    int `json:"evaluated"`
	Incomplete   int `json:"incomplete"`
	NotRequested int `json:"notRequested"`
	WithWarnings int `json:"withWarnings"`
}

// Text keeps the counts together. For example, checking only a package
// manifest leaves four categories unrequested even when the command succeeds.
func (c Coverage) Text() string {
	return fmt.Sprintf("Evaluated %d of %d security evidence categories | %d missing or incomplete | %d with warnings",
		c.Evaluated, c.Total, c.Incomplete+c.NotRequested, c.WithWarnings)
}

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
	Coverage       Coverage `json:"coverage"`
	Checks         []Check  `json:"checks"`
	Unchecked      []string `json:"unchecked"`
}

// summarize groups results by the original flag. For example, the query,
// access and rate-limit results all belong to one controls file. A gap in
// any selected file leaves its category open without erasing other warnings.
func (r *Report) summarize(inputs []Input) {
	gaps, warnings := map[string]bool{}, map[string]bool{}
	for _, c := range r.Checks {
		kind := inputs[c.File-1].Kind
		switch c.Status {
		case Incomplete:
			gaps[kind] = true
		case Review:
			warnings[kind] = true
		}
	}
	total := len(InputKinds())
	r.Coverage = Coverage{
		Total: total, Evaluated: total - len(r.Unchecked) - len(gaps),
		Incomplete: len(gaps), NotRequested: len(r.Unchecked), WithWarnings: len(warnings),
	}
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
	files := "files"
	if r.FilesRequested == 1 {
		files = "file"
	}
	fmt.Fprintf(&b, "Security evidence | %s | %d %s requested\n%s\n%s", r.Verdict, r.FilesRequested, files, r.Coverage.Text(), r.Scope)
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
		fmt.Fprintf(&b, "\n\nNot requested (%d)", len(r.Unchecked))
		for _, kind := range r.Unchecked {
			fmt.Fprintf(&b, "\n- %s", NextInput(kind))
		}
	}
	return b.String()
}
