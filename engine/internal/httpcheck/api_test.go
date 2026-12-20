package httpcheck

// These tests use a temporary local server with known answers so a failure points to the
// comparison or the session rules.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestAPIResponseChecks tries replies with the right status but a wrong type, duplicate field
// or oversized body. Each must report the specific problem.
func TestAPIResponseChecks(t *testing.T) {
	var followed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/outside" {
			followed.Store(true)
			return
		}
		if r.Method != "PUT" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Cookie") != "" {
			t.Error("wrong scope")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != `{"size":2}` {
			t.Error("wrong request")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Mode", "test")
		switch r.URL.Path {
		case "/type":
			w.Header().Set("Content-Type", "text/plain")
		case "/header":
			w.Header().Add("X-Mode", "unexpected")
		case "/big":
			fmt.Fprint(w, strings.Repeat("x", maxJSONBytes+1))
			return
		case "/redirect":
			http.Redirect(w, r, "/outside", 302)
			return
		case "/duplicate":
			fmt.Fprint(w, `{"ok":true,"ok":true}`)
			return
		case "/deep":
			fmt.Fprint(w, strings.Repeat("[", 35)+strings.Repeat("]", 35))
			return
		case "/tail":
			fmt.Fprint(w, `{"ok":true} {}`)
			return
		case "/string":
			fmt.Fprint(w, `{"ok":"true"}`)
			return
		case "/array":
			fmt.Fprint(w, `{"ok":true,"items":[]}`)
			return
		case "/status":
			w.WriteHeader(400)
			return
		}
		fmt.Fprint(w, `{"ok":true,"items":[{"size":2}]}`)
	}))
	defer srv.Close()
	s, err := NewSession(false)
	if err != nil {
		t.Fatal(err)
	}
	a := Call{Kind: "api", Method: "PUT", Body: []Field{{"size", json.RawMessage("2")}}, Expect: Expectation{Status: 200, MediaType: "application/json", Headers: []Header{{"x-mode", "test"}}, JSON: []Assertion{{"/ok", json.RawMessage("true")}, {"/items/0/size", json.RawMessage("2")}}}}
	for path, want := range map[string]string{"/ok": "", "/status": "STATUS_MISMATCH", "/header": "HEADER_MISMATCH", "/type": "MEDIA_TYPE_MISMATCH", "/big": "RESPONSE_LIMIT", "/redirect": "REDIRECT_DENIED", "/duplicate": "INVALID_JSON_RESPONSE", "/deep": "INVALID_JSON_RESPONSE", "/tail": "INVALID_JSON_RESPONSE", "/string": "JSON_MISMATCH_1", "/array": "JSON_MISMATCH_2"} {
		a.Path = path
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		got := s.Run(ctx, srv.URL, a)
		cancel()
		if got.Code != want || (got.Outcome == "PASS") != (want == "") {
			t.Error(path, got)
		}
	}
	if followed.Load() {
		t.Fatal("followed redirect")
	}
	for _, bad := range []string{"authorization", "password", "cookie", "token", "api-key", "../name"} {
		a.Body[0].Name = bad
		if a.Valid(srv.URL) {
			t.Error(bad)
		}
	}
}

// TestSessionIsolation checks that a sign-in cookie follows only linked requests. Even the next
// anonymous call to the same server must arrive without it.
func TestSessionIsolation(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/missing":
			return
		case "/invalid":
			w.Header().Set("Set-Cookie", "sid=private-input; Path=/; Domain=example.invalid")
		case "/login":
			w.Header().Set("Set-Cookie", "sid=private-input; Path=/; HttpOnly")
		case "/anonymous":
			if r.Header.Get("Cookie") != "" {
				t.Error("implicit cookie")
			}
		case "/logout", "/retained":
			if r.Header.Get("Cookie") != "sid=private-input" {
				t.Error("missing cookie")
			}
			value := "sid=private-input; Path=/"
			if r.URL.Path == "/logout" {
				value = "sid=; Path=/; Max-Age=0"
			}
			w.Header().Set("Set-Cookie", value)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	ok := Expectation{Status: 200}
	s := &Session{}
	for path, want := range map[string]string{"/invalid": "SESSION_COOKIE_INVALID", "/missing": "SESSION_COOKIE_MISSING", "/login": ""} {
		candidate := &Session{user: rand.Text(), password: rand.Text()}
		got := candidate.Run(ctx, srv.URL, Call{Kind: "login", ID: "signin", Method: "POST", Path: path, Cookie: "sid", Expect: ok})
		if got.Code != want {
			t.Fatal(path, got)
		}
		if want == "" {
			s = candidate
		}
	}
	a := Call{Kind: "api", Method: "GET", Path: "/anonymous", Expect: ok}
	if got := s.Run(ctx, srv.URL, a); got.Outcome != "PASS" {
		t.Fatal(got)
	}
	a.Session = "signin"
	if got := s.Run(ctx, srv.URL+"/", a); got.Code != "SESSION_UNAVAILABLE" {
		t.Fatal(got)
	}
	a.Kind, a.Method, a.Path = "logout", "POST", "/retained"
	if got := s.Run(ctx, srv.URL, a); got.Code != "SESSION_NOT_CLEARED" {
		t.Fatal(got)
	}
	a.Path = "/logout"
	if got := s.Run(ctx, srv.URL, a); got.Outcome != "PASS" {
		t.Fatal(got)
	}
	if got := s.Run(ctx, srv.URL, a); got.Code != "SESSION_UNAVAILABLE" || hits.Load() != 6 {
		t.Fatal(got, hits.Load())
	}
}
