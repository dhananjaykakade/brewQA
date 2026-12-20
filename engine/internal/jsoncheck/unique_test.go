package jsoncheck

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestUnique preserves the HTTP and MCP depth limits when sharing the decoder.
// Equal names in separate objects are fine. Escaped aliases in one object are not.
func TestUnique(t *testing.T) {
	for _, limit := range []int{16, 32} {
		for _, tc := range []struct {
			data string
			want bool
		}{
			{strings.Repeat("[", limit) + "1" + strings.Repeat("]", limit), true},
			{strings.Repeat("[", limit+1) + "1" + strings.Repeat("]", limit+1), false},
			{`[{"a":1},{"a":2}]`, true},
			{`{"nested":{"a":1,"\u0061":2}}`, false},
			{`{"a":[]`, false},
		} {
			d := json.NewDecoder(strings.NewReader(tc.data))
			if got := Unique(d, limit); got != tc.want {
				t.Errorf("limit %d, input %s: got %t", limit, tc.data, got)
			}
		}
	}
}
