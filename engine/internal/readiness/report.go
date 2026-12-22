// Package readiness combines named local test results and security observations
// into a release review. It never runs a test or approves a deployment.
package readiness

import (
	"fmt"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
	"github.com/dhananjaykakade/brewQA/engine/internal/security"
)

// Item points back to a numbered input without exposing its name or contents.
// For example, run 2, check 3 means the third result in the second saved run.
type Item struct {
	Run      int    `json:"run,omitempty"`
	Task     int    `json:"task,omitempty"`
	File     int    `json:"file,omitempty"`
	Area     string `json:"area"`
	Severity string `json:"severity,omitempty"`
	Evidence string `json:"evidence"`
	Next     string `json:"next,omitempty"`
}

// Report separates a demonstrated failure from a missing check. Human decisions
// remain explicit even if every selected local comparison succeeded.
type Report struct {
	Verdict          string            `json:"verdict"`
	Scope            string            `json:"scope"`
	SecurityCoverage security.Coverage `json:"securityCoverage"`
	Blockers         []Item            `json:"blockers"`
	Missing          []Item            `json:"missing"`
	Review           []Item            `json:"review"`
	Checked          []Item            `json:"checked"`
	Manual           []string          `json:"manual"`
}

// finish puts failures first. For example, a missing bundle cannot hide a
// failing checkout. Local evidence alone always leaves a human release decision.
func (r *Report) finish() {
	switch {
	case len(r.Blockers) > 0:
		r.Verdict = plan.NotReady
	case len(r.Missing) > 0:
		r.Verdict = plan.Incomplete
	default:
		r.Verdict = plan.ReviewNeeded
	}
	r.Scope = "Only the supplied local evidence was reviewed. This report cannot approve a deployment."
	r.Manual = []string{
		"Confirm these results describe the same current build, isolated test environment and intended business rules.",
		"Check deployment settings, permissions, secret storage and monitoring with the people who operate the service.",
		"Verify a test record survives a fresh session, then check cleanup and recovery in a disposable database.",
		"Confirm external services use test accounts and check failure handling, including any payments and file uploads.",
		"Review the backup, restore and rollback rehearsal before making a release decision.",
	}
}

// Text presents the same safe evidence as JSON. A reader sees release blockers
// first, followed by gaps, warnings, completed checks and manual follow-up.
func (r Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Release review | %s\n%s\n%s", r.Verdict, r.SecurityCoverage.Text(), r.Scope)
	for _, section := range []struct {
		label string
		items []Item
	}{
		{"Release blockers", r.Blockers}, {"Missing evidence", r.Missing}, {"Needs review", r.Review}, {"Checked locally", r.Checked},
	} {
		if len(section.items) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n\n%s (%d)", section.label, len(section.items))
		for _, item := range section.items {
			b.WriteString("\n- ")
			if item.Run > 0 {
				fmt.Fprintf(&b, "Run %d", item.Run)
				if item.Task > 0 {
					fmt.Fprintf(&b, ", check %d", item.Task)
				}
				b.WriteString(" | ")
			}
			if item.File > 0 {
				fmt.Fprintf(&b, "File %d | ", item.File)
			}
			b.WriteString(item.Area)
			if item.Severity != "" {
				fmt.Fprintf(&b, " | %s", item.Severity)
			}
			fmt.Fprintf(&b, " | %s", item.Evidence)
			if item.Next != "" {
				fmt.Fprintf(&b, "\n  Next step: %s", item.Next)
			}
		}
	}
	b.WriteString("\n\nStill needs human confirmation")
	for _, line := range r.Manual {
		fmt.Fprintf(&b, "\n- %s", line)
	}
	return b.String()
}
