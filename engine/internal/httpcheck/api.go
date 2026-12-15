package httpcheck

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxJSONBytes = 1 << 20

// Session belongs to one serial execution. It never flows into the CLI,
// MCP response, browser, child process or evidence writer.
type Session struct {
	user, password string
	cookie         *http.Cookie
	cookieTime     time.Time
	login, origin  string
}

func NewSession(auth bool) (*Session, error) {
	s := &Session{}
	if auth {
		s.user = os.Getenv("BREWQA_TEST_USER")
		s.password = os.Getenv("BREWQA_TEST_PASSWORD")
		if !printable.MatchString(s.user) || !printable.MatchString(s.password) || strings.TrimSpace(s.user) == "" || strings.TrimSpace(s.password) == "" {
			return nil, errors.New("TEST_IDENTITY_REQUIRED")
		}
	}
	return s, nil
}

type Call struct {
	ID, Kind, Method, Path, Session, Cookie string
	Body                                    []Field
	Expect                                  Expectation
}

func (a Call) Valid(target string) bool {
	if !Allowed(target, a.Path) || !a.Expect.ValidAPI() || !ValidFields(a.Body) {
		return false
	}
	switch a.Kind {
	case "login":
		return a.Method == "POST" && a.Expect.Status/100 == 2 && a.Session == "" && fieldName.MatchString(a.Cookie) && a.Body == nil
	case "logout":
		return a.Method == "POST" && a.Expect.Status/100 == 2 && a.Session != "" && a.Cookie == "" && a.Body == nil
	case "api":
		if a.Cookie != "" {
			return false
		}
		switch a.Method {
		case "GET", "DELETE":
			return a.Body == nil
		case "POST", "PUT", "PATCH":
			return len(a.Body) > 0
		}
	}
	return false
}

func (s *Session) payload(a Call) ([]byte, error) {
	if a.Kind == "login" {
		if s.user == "" || s.password == "" || s.login != "" {
			return nil, errors.New("TEST_IDENTITY_REQUIRED")
		}
		data, err := json.Marshal(struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}{s.user, s.password})
		s.user, s.password = "", ""
		return data, err
	}
	if len(a.Body) == 0 {
		return nil, nil
	}
	body := map[string]json.RawMessage{}
	for _, f := range a.Body {
		body[f.Name] = f.Value
	}
	return json.Marshal(body)
}

func (s *Session) update(a Call, resp *http.Response) string {
	if a.Kind != "login" && a.Kind != "logout" {
		return ""
	}
	name := a.Cookie
	if a.Kind == "logout" {
		name = s.cookie.Name
	}
	var match *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name != name {
			continue
		}
		if match != nil || c.Domain != "" || c.Path != "/" || c.Secure || c.Valid() != nil {
			return "SESSION_COOKIE_INVALID"
		}
		match = c
	}
	if match == nil {
		return "SESSION_COOKIE_MISSING"
	}
	expired := match.MaxAge < 0 || (!match.Expires.IsZero() && !match.Expires.After(time.Now()))
	if a.Kind == "logout" {
		if !expired {
			return "SESSION_NOT_CLEARED"
		}
		s.cookie = nil
		return ""
	}
	if expired || match.Value == "" || len(match.Value) > 4096 {
		return "SESSION_COOKIE_INVALID"
	}
	s.login = a.ID
	s.cookie = match
	s.cookieTime = time.Now()
	return ""
}

func (s *Session) Run(ctx context.Context, target string, a Call) (result Result) {
	started := time.Now()
	defer func() {
		result.DurationMS = time.Since(started).Milliseconds()
		if err := ctx.Err(); err != nil {
			result.Outcome, result.Code = "ERROR", "TEST_TIMEOUT"
			if errors.Is(err, context.Canceled) {
				result.Code = "CANCELLED"
			}
		}
	}()
	result = Result{Outcome: "BLOCKED", Expected: a.Expect.Status, Code: "API_SCOPE_DENIED"}
	if !a.Valid(target) {
		return
	}
	var cookie *http.Cookie
	if a.Session != "" {
		if s.cookie == nil || s.origin != target || s.login != a.Session || s.cookie.MaxAge > 0 && int(time.Since(s.cookieTime)/time.Second) >= s.cookie.MaxAge || !s.cookie.Expires.IsZero() && !s.cookie.Expires.After(time.Now()) {
			result.Code = "SESSION_UNAVAILABLE"
			return
		}
		cookie = s.cookie
	}
	data, err := s.payload(a)
	if err != nil {
		result.Code = "API_INPUT_DENIED"
		return
	}
	resp, err := send(ctx, target, a.Path, a.Method, data, cookie)
	if err != nil {
		result.Outcome, result.Code = "ERROR", "HTTP_UNAVAILABLE"
		return
	}
	result.Actual = resp.StatusCode
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxJSONBytes+1))
	if closeErr := resp.Body.Close(); readErr != nil || closeErr != nil {
		result.Outcome, result.Code = "ERROR", "API_READ_ERROR"
		return
	}
	if resp.StatusCode/100 == 3 {
		result.Code = "REDIRECT_DENIED"
		return
	}
	if len(body) > maxJSONBytes {
		result.Code = "RESPONSE_LIMIT"
		return
	}
	result.Code = a.Expect.compare(resp, body)
	if result.Code == "" {
		result.Code = s.update(a, resp)
		if a.Kind == "login" && result.Code == "" {
			s.origin = target
		}
	}
	result.Outcome = "PASS"
	if result.Code != "" {
		result.Outcome = "FAIL"
	}
	return
}
