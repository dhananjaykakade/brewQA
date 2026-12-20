package security

import (
	"bytes"
	"fmt"
	"regexp"
)

// warningSigns mirrors the three warning families in scripts/secret-rules.mjs.
// Even a long example password can match. A person must decide privately
// whether the value is real. No attempted login or key validation is needed.
var warningSigns = []struct {
	label   string
	pattern *regexp.Regexp
}{
	{"A private key marker", regexp.MustCompile(`-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----`)},
	{"A value shaped like a service credential", regexp.MustCompile(`\b(?:gh[pousr]_[a-zA-Z0-9]{36,}|github_pat_[a-zA-Z0-9_]{60,}|AKIA[A-Z0-9]{16}|sk_live_[a-zA-Z0-9]{16,})\b`)},
	{"A long value assigned to a credential field", regexp.MustCompile(`(?i)\b(?:(?:next_public|vite|react_app|public)_)?(?:password|api[_-]?key|client[_-]?secret|access[_-]?token)\s*["']?\s*[:=]\s*["'][^\s"']{12,}["']`)},
}

// exposure reports only the first line for each kind of warning. For example,
// a possible key in minified JavaScript yields a line number, never a snippet.
func (r *Report) exposure(file int, kind string, data []byte) {
	found := false
	for _, rule := range warningSigns {
		loc := rule.pattern.FindIndex(data)
		if loc == nil {
			continue
		}
		found = true
		line := 1 + bytes.Count(data[:loc[0]], []byte{'\n'})
		action := "Check privately. If real, revoke or rotate it and move it to server-side secret storage."
		verify := "Review the corrected source again and confirm the old value was retired if real."
		if kind == "bundle" {
			action = "This file may reach visitors. If the value is private, revoke or rotate it, remove it from client code and rebuild."
			verify = "Review the rebuilt public file again and confirm the old value was retired if real."
		}
		r.add(Check{File: file, Area: kind, Status: Review, Severity: "high",
			Evidence: fmt.Sprintf("%s first appears on line %d. The value is hidden.", rule.label, line), Fix: action, Verify: verify})
	}
	if !found {
		r.add(Check{File: file, Area: kind, Status: Checked, Evidence: "No matching key markers, service credential formats or quoted credential assignments in this file."})
	}
}
