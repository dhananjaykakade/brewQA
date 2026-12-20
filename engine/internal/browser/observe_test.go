package browser

// Feed sample browser replies to the audit so malformed data can be tested without launching
// Chrome.

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// TestAuditTransport checks that impossible counts or failed masking stop capture. A reply
// containing private text must not put it in the result.
func TestAuditTransport(t *testing.T) {
	for _, tc := range []struct{ state, counts, code string }{
		{"ok", "[0,0,0,0,0,0]", ""},
		{"ok", "[2,1,1,1,1,1]", "DOM_ISSUES"},
		{"ok", "[0,0,-1,0,0,0]", "BROWSER_PROTOCOL"},
		{"limit", "[]", "DOM_LIMIT"},
		{"navigation", "[]", "BROWSER_NAVIGATION_DENIED"},
		{"mask", "[]", "SCREENSHOT_MASK_FAILED"},
	} {
		var out bytes.Buffer
		input := `{"id":1,"result":{"result":{"value":{"state":"` + tc.state + `","counts":` + tc.counts + `,"secret":"private-input"}}}}` + "\x00" + `{"id":2,"result":{"data":"YWJj"}}` + "\x00"
		p := newPage(newClient(t.Context(), &out, strings.NewReader(input)), "http://localhost:3000", "/", nil)
		o := Observation{Audit: true, Capture: true}
		err := p.observePage(&o, 0, "", true)
		if err != nil && err.Error() != tc.code || err == nil && tc.code != "" {
			t.Fatal(tc, err)
		}
		if tc.code == "DOM_ISSUES" {
			if len(o.Issues) != 6 || o.Issues[0].Count != 2 || o.Issues[5].Code != "HORIZONTAL_OVERFLOW" || string(o.PNG) != "abc" {
				t.Fatal(o.Issues)
			}
			raw, err := json.Marshal(o)
			if err != nil || bytes.Contains(raw, []byte("YWJj")) || bytes.Contains(raw, []byte("private-input")) {
				t.Fatal("unexpected payload")
			}
		}
		if tc.state != "ok" && strings.Contains(out.String(), "Page.captureScreenshot") {
			t.Fatal("capture despite failed preflight")
		}
	}
}

// TestFormInventoryBoundary checks that only expected types, flags and counts can be shared. A
// made-up keyboard hint is discarded with the invalid reply.
func TestFormInventoryBoundary(t *testing.T) {
	for _, tc := range []struct {
		forms string
		ok    bool
	}{
		{`{"fields":[]}`, true},
		{`{"fields":[{"form":1,"kind":"url","name":"private-input"}]}`, true},
		{`null`, false},
		{`{"fields":[{"kind":"private-input"}]}`, false},
		{`{"fields":[{"kind":"text","inputMode":"private-input"}]}`, false},
		{`{"fields":[{"form":2,"kind":"email"}]}`, false},
		{`{"fields":[],"hidden":-1}`, false},
		{`{"fields":[],"omitted":1}`, false},
	} {
		input := `{"id":1,"result":{"result":{"value":{"state":"ok","counts":[0,0,0,0,0,0],"forms":` + tc.forms + `}}}}` + "\x00"
		p := newPage(newClient(t.Context(), &bytes.Buffer{}, strings.NewReader(input)), "http://localhost:3000", "/", nil)
		o := Observation{Audit: true, CollectForms: true}
		err := p.observePage(&o, 0, "", true)
		if (err == nil) != tc.ok || (o.Forms != nil) != tc.ok {
			t.Fatal(tc, err)
		}
		raw, err := json.Marshal(o.Forms)
		if err != nil || bytes.Contains(raw, []byte("private-input")) {
			t.Fatal("arbitrary metadata escaped")
		}
	}
}

// TestExampleBoundary rejects unrequested or invented output, even when it looks like a
// plausible email address. A sensitive field must leave without any proposed answer.
func TestExampleBoundary(t *testing.T) {
	for _, tc := range []struct {
		suggestion  string
		request, ok bool
	}{
		{`{"value":"sam@example.test","reason":"email"}`, true, true},
		{`{"value":"private-input","reason":"email"}`, true, false},
		{`{"value":"sam@example.test","reason":"private-input"}`, true, false},
		{`{"value":"sam@example.test","reason":"email","question":"private-input"}`, true, false},
		{`{"reason":"rules"}`, true, true},
		{`{"reason":"ask"}`, false, false},
		{`null`, true, false},
	} {
		input := `{"id":1,"result":{"result":{"value":{"state":"ok","counts":[0,0,0,0,0,0],"forms":{"fields":[{"kind":"email","labeled":true,"suggestion":` + tc.suggestion + `}]}}}}}` + "\x00"
		p := newPage(newClient(t.Context(), &bytes.Buffer{}, strings.NewReader(input)), "http://localhost:3000", "/", nil)
		o := Observation{Audit: true, CollectForms: true, Suggest: tc.request}
		if err := p.observePage(&o, 0, "", true); (err == nil) != tc.ok || (o.Forms != nil) != tc.ok {
			t.Fatal(tc, err)
		}
	}
	field := Field{Kind: "password", Labeled: true, Suggestion: &Suggestion{Reason: "name", Value: "Sam"}}
	if !field.explain() || field.Suggestion.Value != "" || field.Suggestion.Question == "" {
		t.Fatal("sensitive control received a suggestion")
	}
}

// TestLargeScreenshotReplyOnly confirms that only an explicitly requested screenshot can use
// the larger message allowance.
func TestLargeScreenshotReplyOnly(t *testing.T) {
	raw := `{"id":1,"result":{"data":"` + strings.Repeat("a", 1<<20) + `"}}` + "\x00"
	for _, method := range []string{"Page.enable", "Page.captureScreenshot"} {
		c := newClient(t.Context(), &bytes.Buffer{}, strings.NewReader(raw))
		if err := c.call(method, params{}, nil); (err == nil) != (method == "Page.captureScreenshot") {
			t.Fatal(method, err)
		}
	}
}
