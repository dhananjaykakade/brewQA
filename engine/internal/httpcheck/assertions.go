package httpcheck

// An assertion is a statement about the answer we expect. For example, receiving a 200 response
// can still fail if the first item has the wrong quantity.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Field pairs a request name with a simple value, such as quantity set to 2.
type Field struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// Assertion identifies one value in a reply. The path /items/0/quantity means the quantity of
// the first item.
type Assertion struct {
	Pointer string          `json:"pointer"`
	Equals  json.RawMessage `json:"equals"`
}

// Header describes one piece of response information, such as an expected X-Mode value of test.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Expectation groups the promises for one task. An API check can require both status 200 and a
// JSON reply.
type Expectation struct {
	// Status is the expected HTTP reply number, such as 200 for the home page.
	Status int `json:"status,omitempty"`
	// ExitCode describes a build result. The reviewed build must exit with zero.
	ExitCode *int `json:"exitCode,omitempty"`
	// MediaType checks the format of the answer, for example application/json.
	MediaType string `json:"mediaType,omitempty"`
	// Headers checks selected details sent alongside the answer.
	Headers []Header `json:"headers,omitempty"`
	// JSON checks individual values in the reply, such as the number of menu items.
	JSON []Assertion `json:"json,omitempty"`
}

var (
	// fieldName accepts short names such as item-count for API fields.
	fieldName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
	// sensitive blocks names associated with secrets, including password and token.
	sensitive = regexp.MustCompile(`(?i)pass(word|wd)|(^|/)pass($|/)|authorization|secret|credential|token|cookie|api[-_]?key|session`)
	// pointer limits a path such as /items/0/name to eight parts.
	pointer = regexp.MustCompile(`^(/[A-Za-z0-9_.-]{1,64}){1,8}$`)
	// printable limits short text to visible ASCII characters and spaces.
	printable = regexp.MustCompile(`^[ -~]{1,256}$`)
	// media recognizes the two parts of a type such as application/json.
	media = regexp.MustCompile(`^[a-z0-9.+-]+/[a-z0-9.+-]+$`)
)

// validScalar allows short printable text, true or false, and safe whole numbers. A price with
// a decimal point needs a different representation.
func validScalar(raw json.RawMessage) bool {
	if len(raw) > 1600 {
		return false
	}
	var value any // JSON scalars only. Do not coerce strings, numbers or booleans.
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&value) != nil {
		return false
	}
	switch v := value.(type) {
	case bool:
		return true
	case string:
		return v == "" || printable.MatchString(v)
	case json.Number:
		n, err := v.Int64()
		return err == nil && n >= -9007199254740991 && n <= 9007199254740991
	}
	return false
}

// ValidFields checks up to 16 request fields. Repeating quantity or including a password-like
// name makes the request invalid.
func ValidFields(fields []Field) bool {
	if fields != nil && (len(fields) == 0 || len(fields) > 16) {
		return false
	}
	seen := map[string]bool{}
	for _, f := range fields {
		if !fieldName.MatchString(f.Name) || sensitive.MatchString(f.Name) || seen[f.Name] || !validScalar(f.Value) {
			return false
		}
		seen[f.Name] = true
	}
	return true
}

// Plain reports whether only a status check was specified. Adding a header comparison makes
// this false.
func (e Expectation) Plain() bool {
	return e.MediaType == "" && e.Headers == nil && e.JSON == nil && e.ExitCode == nil
}

// ValidAPI rejects impossible or unsafe combinations. A 204 response promises no content, so it
// cannot also promise a JSON field.
func (e Expectation) ValidAPI() bool {
	if e.ExitCode != nil || e.Status < 200 || e.Status > 599 || e.Status/100 == 3 {
		return false
	}
	if e.MediaType != "" && (len(e.MediaType) > 96 || !media.MatchString(e.MediaType)) {
		return false
	}
	if e.Headers != nil && (len(e.Headers) == 0 || len(e.Headers) > 8) {
		return false
	}
	if e.JSON != nil && (len(e.JSON) == 0 || len(e.JSON) > 16 || e.Status == 204 || e.Status == 205 || (e.MediaType != "" && !isJSON(e.MediaType))) {
		return false
	}
	headers := map[string]bool{}
	for _, h := range e.Headers {
		name := http.CanonicalHeaderKey(h.Name)
		if !fieldName.MatchString(h.Name) || sensitive.MatchString(h.Name) || name == "Content-Type" || !printable.MatchString(h.Value) || headers[name] {
			return false
		}
		headers[name] = true
	}
	seen := map[string]bool{}
	for _, c := range e.JSON {
		if !pointer.MatchString(c.Pointer) || !validScalar(c.Equals) || seen[c.Pointer] || sensitive.MatchString(c.Pointer) {
			return false
		}
		seen[c.Pointer] = true
	}
	return true
}

// isJSON recognizes JSON media types, including formats ending in +json.
func isJSON(kind string) bool { return kind == "application/json" || strings.HasSuffix(kind, "+json") }

// uniqueResponse walks the whole reply before comparison. Two quantity keys could otherwise
// make the result depend on which one was read.
// Reject ambiguous keys and over-deep responses before checking paths. A
// duplicate field must never mask a different value in the same response.
func uniqueResponse(d *json.Decoder, depth int) bool {
	if depth > 32 {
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
			if err != nil || !ok || seen[k] || !uniqueResponse(d, depth+1) {
				return false
			}
			seen[k] = true
		}
	case json.Delim('['):
		for d.More() {
			if !uniqueResponse(d, depth+1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

// matches follows the approved path one step at a time. A number 2 fails an expectation for the
// text "2".
// The root is parsed JSON, never a path or executable expression.
func (a Assertion) matches(root any) bool {
	value := root
	for _, part := range strings.Split(a.Pointer[1:], "/") {
		switch v := value.(type) {
		case map[string]any:
			var found bool
			value, found = v[part]
			if !found {
				return false
			}
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(v) || strconv.Itoa(i) != part {
				return false
			}
			value = v[i]
		default:
			return false
		}
	}
	var expected any
	d := json.NewDecoder(bytes.NewReader(a.Equals))
	d.UseNumber()
	if d.Decode(&expected) != nil {
		return false
	}
	return expected == value
}

// compare returns the first mismatch code. For example, a wrong status takes priority over a
// missing header.
func (e Expectation) compare(resp *http.Response, body []byte) string {
	if resp.StatusCode != e.Status {
		return "STATUS_MISMATCH"
	}
	if e.MediaType != "" || len(e.JSON) > 0 {
		kind, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		if err != nil || len(resp.Header.Values("Content-Type")) != 1 || e.MediaType != "" && kind != e.MediaType || len(e.JSON) > 0 && !isJSON(kind) {
			return "MEDIA_TYPE_MISMATCH"
		}
	}
	for _, h := range e.Headers {
		vals := resp.Header.Values(h.Name)
		if len(vals) != 1 || vals[0] != h.Value {
			return "HEADER_MISMATCH"
		}
	}
	if len(e.JSON) == 0 {
		return ""
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if !utf8.Valid(body) || !uniqueResponse(d, 0) {
		return "INVALID_JSON_RESPONSE"
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return "INVALID_JSON_RESPONSE"
	}
	var root any
	d = json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if d.Decode(&root) != nil {
		return "INVALID_JSON_RESPONSE"
	}
	for i, check := range e.JSON {
		if !check.matches(root) {
			return "JSON_MISMATCH_" + strconv.Itoa(i+1)
		}
	}
	return ""
}
