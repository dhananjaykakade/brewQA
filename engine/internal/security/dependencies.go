package security

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/jsoncheck"
)

// object keeps field names exact. For example, "Total" cannot replace "total".
type object map[string]json.RawMessage

// document checks one whole file before reading fields. A repeated key, even
// one hidden in an ignored field, would make the evidence ambiguous.
func document(data []byte) object {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if !jsoncheck.Unique(d, 32) {
		return nil
	}
	return fields(data)
}

// fields reads an object from a checked document. A missing or null section
// stays distinct from an explicitly empty collection.
func fields(data []byte) object {
	var v object
	if json.Unmarshal(data, &v) != nil {
		return nil
	}
	return v
}

// number returns -1 for missing, negative or malformed counts. For example,
// null must never become a count of zero warnings.
func (o object) number(name string) int {
	raw := o[name]
	var n int
	if len(raw) == 0 || raw[0] < '0' || raw[0] > '9' || json.Unmarshal(raw, &n) != nil || n > 1_000_000 {
		return -1
	}
	return n
}

// declarations counts each declared entry in its section. For example, the
// same name can appear as both a development and a peer dependency.
func declarations(manifest object) ([4]int, bool) {
	counts := [4]int{}
	found := false
	for i, key := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		raw, ok := manifest[key]
		if !ok {
			continue
		}
		group := fields(raw)
		if group == nil {
			return counts, false
		}
		found = true
		for name, value := range group {
			var spec string
			if strings.TrimSpace(name) == "" || json.Unmarshal(value, &spec) != nil || strings.TrimSpace(spec) == "" {
				return counts, false
			}
		}
		counts[i] = len(group)
	}
	return counts, found
}

// inventory distinguishes package declarations from installed versions.
func (r *Report) inventory(file int, data []byte) {
	counts, found := declarations(document(data))
	if !found {
		r.missing(file, "manifest", "The dependency inventory is missing or unreadable.",
			"Supply a package.json with at least one dependency section mapping package names to version strings.")
		return
	}
	r.add(Check{File: file, Area: "manifest", Status: Checked, Evidence: fmt.Sprintf(
		"Declared entries: %d regular, %d development, %d optional, %d peer. Installed versions and indirect dependencies remain unverified.", counts[0], counts[1], counts[2], counts[3])})
}

// levels follows npm's severity order, from informational to critical.
var levels = [5]string{"info", "low", "moderate", "high", "critical"}

// auditTotals compares the npm v2 severity summary with every reported package.
// Only counts survive. Names, links, fix commands and advisory text stay private.
func auditTotals(report object) ([5]int, bool) {
	var counts [5]int
	entries := fields(report["vulnerabilities"])
	summary := fields(fields(report["metadata"])["vulnerabilities"])
	if report.number("auditReportVersion") != 2 || report["error"] != nil || entries == nil ||
		len(summary) != len(levels)+1 || summary.number("total") != len(entries) {
		return counts, false
	}
	for name, entry := range entries {
		var severity string
		if strings.TrimSpace(name) == "" || json.Unmarshal(fields(entry)["severity"], &severity) != nil {
			return counts, false
		}
		i := slices.Index(levels[:], severity)
		if i < 0 {
			return counts, false
		}
		counts[i]++
	}
	for i, level := range levels {
		if summary.number(level) != counts[i] {
			return counts, false
		}
	}
	return counts, true
}

// pnpmTotals checks the redacted output of projects/pnpm-audit.mjs. For
// example, three affected versions need three ratings, including any that
// lack a published score. A missing list is different from an empty list.
func pnpmTotals(report object) ([5]int, int, bool) {
	var counts [5]int
	var ratings []string
	total, affected := report.number("packages"), report.number("affected")
	if len(report) != 4 || report.number("pnpmAuditVersion") != 1 || total < 1 ||
		affected < 0 || affected > total || json.Unmarshal(report["ratings"], &ratings) != nil ||
		ratings == nil || len(ratings) != affected {
		return counts, 0, false
	}
	unrated := 0
	for _, rating := range ratings {
		if rating == "unrated" {
			unrated++
			continue
		}
		i := slices.Index(levels[:], rating)
		if i < 0 {
			return counts, 0, false
		}
		counts[i]++
	}
	return counts, unrated, true
}

// audit reads an existing report offline. For example, two affected packages
// remain a warning even if the manifest itself is well formed. An unrated
// advisory still needs review, even when no rated findings are present.
func (r *Report) audit(file int, data []byte) {
	report := document(data)
	var counts [5]int
	var ok bool
	var unrated int
	c := Check{File: file, Area: "audit", Status: Checked}
	if report["pnpmAuditVersion"] != nil {
		counts, unrated, ok = pnpmTotals(report)
		c.Evidence = fmt.Sprintf("The offline pnpm review flags %d of %d locked versions. %d critical, %d high, %d moderate, %d low, %d informational and %d unrated.",
			report.number("affected"), report.number("packages"), counts[4], counts[3], counts[2], counts[1], counts[0], unrated)
	} else {
		counts, ok = auditTotals(report)
		c.Evidence = fmt.Sprintf("The supplied report flags %d critical, %d high, %d moderate, %d low and %d informational package findings.",
			counts[4], counts[3], counts[2], counts[1], counts[0])
	}
	if !ok {
		r.missing(file, "audit", "The dependency report is incomplete or its counts disagree.",
			"Use an npm audit v2 report or a verified pnpm summary from projects/pnpm-audit.mjs for this build.")
		return
	}
	c.Evidence += " Build identity and report age are unverified."
	if unrated > 0 {
		c.Status, c.Severity = Review, "unknown"
	}
	for i := len(counts) - 1; i >= 0; i-- {
		if counts[i] > 0 {
			c.Status, c.Severity = Review, levels[i]
			break
		}
	}
	if c.Status == Review {
		c.Fix = "Open the original report privately. Review affected packages and apply compatible updates in a test copy."
		c.Verify = "Run regression tests and review a fresh report for the same updated build."
	}
	r.add(c)
}
