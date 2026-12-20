package httpcheck

// The tests draw a boundary around one local server. A second address in a reply cannot extend
// that boundary.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestApprovedOrigins checks how localhost, IPv4 and IPv6 addresses are mapped to the requested
// host and port.
func TestApprovedOrigins(t *testing.T) {
	for _, tc := range []struct{ target, host, address string }{
		{"http://localhost:3100/", "localhost:3100", "http://127.0.0.1:3100/health"},
		{"http://127.0.0.1:1", "127.0.0.1:1", "http://127.0.0.1:1/health"},
		{"http://[::1]:65535", "[::1]:65535", "http://[::1]:65535/health"},
	} {
		address, host := endpoint(tc.target, "/health")
		if address != tc.address || host != tc.host {
			t.Errorf("%s yielded %q / %q", tc.target, address, host)
		}
	}
}

// TestDeniedScope rejects invalid hosts and unsafe routes before a request can go out.
func TestDeniedScope(t *testing.T) {
	for _, target := range []string{
		"", "http://example.invalid:8080", "https://localhost:443", "file:///local", "http://127.0.0.2:80", "http://localhost", "http://localhost:0",
		"http://[localhost]:80", "http://localhost:080", "http://localhost:65536", "http://localhost:80/a", "http://localhost:80?", "http://localhost:80#",
		"http://user@localhost:80", "http://localhost.example.invalid:80", "http://[::ffff:127.0.0.1]:80",
	} {
		if address, _ := endpoint(target, "/"); address != "" {
			t.Errorf("accepted %q", target)
		}
	}
	for _, route := range []string{"", "abc", "/" + strings.Repeat("a", maxPathBytes), "//redirect", "/a/../b", "/a/./b", "/%2f", "/p?x=1", "/#here", "/a\\b", "/p\nx"} {
		if address, _ := endpoint("http://localhost:80", route); address != "" {
			t.Errorf("accepted route %q", route)
		}
	}
	for _, status := range []int{199, 600} {
		r := Run(t.Context(), "", "/", status)
		if r.Outcome != "BLOCKED" || r.Code != "INVALID_EXPECTATION" {
			t.Errorf("got %+v", r)
		}
	}
}

// TestStatusAndNoRedirect counts requests to prove that a redirect produces just one visit,
// even if another page is available.
func TestStatusAndNoRedirect(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected request")
		}
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(204)
		case "/move":
			http.Redirect(w, r, "/health", 302)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	for _, tc := range []struct {
		route            string
		expected, actual int
		outcome, code    string
	}{
		{"/health", 204, 204, "PASS", ""}, {"/health", 200, 204, "FAIL", "STATUS_MISMATCH"},
		{"/move", 200, 302, "FAIL", "STATUS_MISMATCH"}, {"/move", 302, 302, "PASS", ""},
	} {
		r := Run(t.Context(), srv.URL, tc.route, tc.expected)
		if r.Outcome != tc.outcome || r.Expected != tc.expected || r.Actual != tc.actual || r.Code != tc.code || r.DurationMS < 0 {
			t.Errorf("got %+v", r)
		}
	}
	if requests.Load() != 4 {
		t.Errorf("expected 4 requests, got %d", requests.Load())
	}
}

// TestTransportFailures distinguishes a closed server from a cancelled request so the report
// can explain which happened.
func TestTransportFailures(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer stop()
	for _, tc := range []struct {
		ctx  context.Context
		code string
	}{{canceled, "CANCELLED"}, {expired, "TEST_TIMEOUT"}, {t.Context(), "HTTP_UNAVAILABLE"}} {
		r := Run(tc.ctx, srv.URL, "/", 200)
		if r.Outcome != "ERROR" || r.Code != tc.code || r.Actual != 0 {
			t.Errorf("want %s, got %+v", tc.code, r)
		}
	}
}
