package browser

// Test the privacy boundary around browser performance measurements.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestSampleOwnedBrowser uses sample process lists. A malformed or ambiguous main process must
// never reach the measurement callback.
func TestSampleOwnedBrowser(t *testing.T) {
	const root = `{"type":"browser","id":2147483646,"cpuTime":0.5}`
	const child = `{"type":"renderer","id":2147483647,"cpuTime":0.25}`
	const version = "Chrome/153.0.1.2"
	maxGroup := root
	for id := 0; id < 63; id++ {
		maxGroup += fmt.Sprintf(`,{"type":"renderer","id":%d,"cpuTime":0}`, 2147483000+id)
	}
	for _, tc := range []struct {
		name, product, entries string
		valid                  bool
	}{
		{"owned", version, child + "," + root, true},
		{"wrong root", version, strings.Replace(root, "2147483646", "115", 1) + "," + child, false},
		{"no root", version, child + "," + strings.Replace(child, "2147483647", "115", 1), false},
		{"no child", version, root, false},
		{"duplicate", version, root + "," + child + "," + child, false},
		{"worker", version, root + "," + strings.Replace(child, "2147483647", fmt.Sprint(os.Getpid()), 1), false},
		{"invalid pid", version, root + "," + strings.Replace(child, "2147483647", "-1", 1), false},
		{"negative CPU", version, root + "," + strings.Replace(child, "0.25", "-1", 1), false},
		{"missing CPU", version, root + `,{"type":"renderer","id":113}`, false},
		{"maximum", version, maxGroup, true},
		{"too many", version, maxGroup + "," + child, false},
		{"unsafe product", "private-input", root + "," + child, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent bytes.Buffer
			input := fmt.Sprintf(`{"id":1,"result":{"product":%q}}`+"\x00"+`{"id":2,"result":{"processInfo":[%s]}}`+"\x00", tc.product, tc.entries)
			c := newClient(t.Context(), &sent, strings.NewReader(input))
			c.browserPID, c.session = 2147483646, "page"
			called := false
			err := c.sample(func(product string, proc Process, children []Process) error {
				called = true
				if tc.name == "maximum" && len(children) == 63 {
					return nil
				}
				if product != version || proc != (Process{2147483646, 500 * time.Millisecond}) ||
					len(children) != 1 || children[0] != (Process{2147483647, 250 * time.Millisecond}) {
					t.Error("wrong process sample")
				}
				return nil
			})
			if called != tc.valid || (tc.valid && err != nil) || (!tc.valid && !errors.Is(err, errProtocol)) {
				t.Fatalf("called=%t, err=%v", called, err)
			}
			if strings.Contains(sent.String(), "sessionId") || c.session != "page" {
				t.Fatal("metadata requests must use the browser target and retain the active page")
			}
		})
	}
}

// TestSamplerIsPrivate proves that the private measurement callback stays out of serialized
// replies, even when a check requests page evidence.
func TestSamplerIsPrivate(t *testing.T) {
	o := Observation{Sample: func(string, Process, []Process) error { return nil }}
	raw, err := json.Marshal(o)
	if err != nil || bytes.Contains(raw, []byte("Sample")) {
		t.Fatal("sampler leaked into JSON")
	}
}
