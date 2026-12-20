// Package httpcheck sends direct, bounded requests to an explicitly chosen loopback origin.
package httpcheck

// A basic page check asks a server on this computer for one approved path and records its
// status. For example, /health might return 200 when the app is ready.

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// deadline sets a five-second limit for an individual request.
	deadline = 5 * time.Second
	// maxHeaderBytes limits reply headers, such as the description of the content type.
	maxHeaderBytes = 64 << 10
	// maxPathBytes caps the length of a page path at 2,048 bytes.
	maxPathBytes = 2048
)

// Result records what happened in a check. Expected 200 and actual 404 explain why a page was
// marked as missing.
type Result struct {
	// Outcome says whether the task passed, failed, was blocked or encountered an error.
	Outcome string `json:"outcome"`
	// Code gives a short reason such as TEST_TIMEOUT without copying a private response.
	Code string `json:"code,omitempty"`
	// Expected records the status requested in the plan.
	Expected int `json:"expectedStatus,omitempty"`
	// Actual records the received status, if a server answered.
	Actual int `json:"actualStatus,omitempty"`
	// ExitCode gives the result of a build that finished. Zero means success.
	ExitCode *int `json:"exitCode,omitempty"`
	// DurationMS records elapsed time in milliseconds, including time spent waiting.
	DurationMS int64 `json:"durationMs"`
}

// validPath allows simple paths such as /orders/2 and excludes a query string that might
// contain private data.
var validPath = regexp.MustCompile(`^/[A-Za-z0-9._~/-]*$`)

// endpoint combines a local address and a path. An outside host or a path that climbs with ".."
// produces no usable destination.
func endpoint(target, route string) (address, host string) {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "http" || u.User != nil || strings.ContainsAny(target, "?#") ||
		(u.Path != "" && u.Path != "/") || u.RawPath != "" || u.Opaque != "" {
		return "", ""
	}
	ip := u.Hostname()
	switch ip {
	case "localhost":
		ip = "127.0.0.1"
	case "127.0.0.1", "::1":
	default:
		return "", ""
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 || strconv.Itoa(port) != u.Port() {
		return "", ""
	}
	if u.Host != net.JoinHostPort(u.Hostname(), u.Port()) || len(route) > maxPathBytes || !validPath.MatchString(route) || strings.Contains(route, "//") {
		return "", ""
	}
	for part := range strings.SplitSeq(route, "/") {
		if part == ".." || part == "." {
			return "", ""
		}
	}
	// Preserve the approved Host header, but never resolve a hostname or use a proxy.
	return "http://" + net.JoinHostPort(ip, u.Port()) + route, u.Host
}

// Allowed applies the same loopback and path policy during preflight and execution.
//
// For example, choosing a local address does not give permission to request an external URL.
func Allowed(target, route string) bool {
	address, _ := endpoint(target, route)
	return address != ""
}

// Get performs one scoped GET. The caller owns the deadline and response body.
// A single RoundTrip neither follows Location nor consults a cookie jar or proxy.
//
// For example, a 302 reply is returned for review without visiting the location it names.
func Get(ctx context.Context, target, route string) (*http.Response, error) {
	return send(ctx, target, route, http.MethodGet, nil, nil)
}

// send builds one direct request. It adds the test cookie only when the caller supplied one for
// this step.
func send(ctx context.Context, target, route, method string, body []byte, cookie *http.Cookie) (*http.Response, error) {
	address, host := endpoint(target, route)
	if address == "" {
		return nil, errors.New("TARGET_DENIED")
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Host = host
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	req.Header.Set("User-Agent", "BrewQA/0.1 (local check)")
	transport := &http.Transport{DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: maxHeaderBytes}
	defer transport.CloseIdleConnections()
	return transport.RoundTrip(req)
}

// Run compares the status under a time limit. A server that never replies produces a different
// result from one that returns 404.
func Run(parent context.Context, target, route string, expected int) (result Result) {
	start := time.Now()
	defer func() { result.DurationMS = time.Since(start).Milliseconds() }()
	result.Expected = expected
	result.Outcome = "BLOCKED"
	if expected < 200 || expected > 599 {
		result.Code = "INVALID_EXPECTATION"
		return
	}
	if !Allowed(target, route) {
		result.Code = "TARGET_DENIED"
		return
	}
	ctx, cancel := context.WithTimeout(parent, deadline)
	defer cancel()
	response, err := Get(ctx, target, route)
	if err != nil {
		result.Outcome = "ERROR"
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			result.Code = "CANCELLED"
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			result.Code = "TEST_TIMEOUT"
		default:
			result.Code = "HTTP_UNAVAILABLE"
		}
		return
	}
	result.Actual = response.StatusCode
	if err := response.Body.Close(); err != nil {
		result.Outcome = "ERROR"
		result.Code = "RESPONSE_CLOSE"
		return
	}
	result.Outcome = "PASS"
	if result.Actual != expected {
		result.Outcome = "FAIL"
		result.Code = "STATUS_MISMATCH"
	}
	return
}
