// Package jsoncheck checks the structure of one untrusted JSON value before
// callers interpret it as a response, an MCP message or local evidence.
package jsoncheck

import "encoding/json"

// Unique consumes one value and rejects duplicate keys and excessive nesting.
// For example, two severity counts under the same key could hide a finding.
// Callers must also check the rest of the document for trailing input.
func Unique(d *json.Decoder, remaining int) bool {
	if remaining < 0 {
		return false
	}
	tok, err := d.Token()
	if err != nil {
		return false
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			key, err := d.Token()
			k, ok := key.(string)
			if err != nil || !ok || seen[k] || !Unique(d, remaining-1) {
				return false
			}
			seen[k] = true
		}
	case json.Delim('['):
		for d.More() {
			if !Unique(d, remaining-1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}
