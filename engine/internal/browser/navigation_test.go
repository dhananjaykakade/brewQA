package browser

// A reviewed link grants one exact move. Changing a page’s internal history without changing
// its address needs no additional request.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestFollowConsumesOneTopLevelRequest checks that only the main page can use a link approval,
// and only once. A child frame cannot spend it.
func TestFollowConsumesOneTopLevelRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/options" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(200)
	}))
	defer srv.Close()
	var sent bytes.Buffer
	p := newPage(newClient(t.Context(), &sent, strings.NewReader("")), srv.URL, "/menu", nil)
	p.status, p.frame = 200, "main"
	// Send a simulated request for a specific frame and path.
	request := func(frame, route string) error {
		return p.request(json.RawMessage(fmt.Sprintf(`{"requestId":"1","frameId":%q,"resourceType":"Document","request":{"method":"GET","url":%q}}`, frame, srv.URL+route)))
	}
	if request("main", "/options") == nil {
		t.Fatal("navigation without grant")
	}
	p.pending = srv.URL + "/options"
	if request("child", "/options") == nil || request("main", "/private") == nil || hits.Load() != 0 {
		t.Fatal("unexpected navigation")
	}
	if err := request("main", "/options"); err != nil {
		t.Fatal(err)
	}
	if request("main", "/options") == nil || hits.Load() != 1 || p.pending != "" || p.document != srv.URL+"/options" {
		t.Fatal("reusable or missing navigation")
	}
}

// TestHistoryStateAtApprovedURL covers an app preparing its history at startup. Adding even a
// query or a fragment to the address is a different transition.
func TestHistoryStateAtApprovedURL(t *testing.T) {
	p := newPage(newClient(t.Context(), &bytes.Buffer{}, strings.NewReader("")), "http://127.0.0.1:4173", "/menu", nil)
	p.frame = "main"
	current := p.document
	// Simulate a router updating browser history while the document stays open.
	history := func(frame, url string) error {
		return p.handle(message{Method: "Page.navigatedWithinDocument", Params: json.RawMessage(fmt.Sprintf(`{"frameId":%q,"url":%q,"navigationType":"historyApi"}`, frame, url))})
	}
	if history("main", current) == nil {
		t.Fatal("accepted history before the approved response")
	}
	p.status = 200
	if err := history("main", current); err != nil || p.loaded || p.document != current {
		t.Fatal("state initialization changed navigation", err)
	}
	if history("child", current) == nil || history("main", current+"?x") == nil ||
		history("main", current+"#x") == nil || history("main", p.origin+"/elsewhere") == nil {
		t.Fatal("accepted an unapproved transition")
	}
	p.pending = p.origin + "/options"
	if history("main", current) == nil || p.pending != p.origin+"/options" || p.loaded {
		t.Fatal("consumed or bypassed a pending follow")
	}
}

// TestClientNavigation checks navigation inside a single-page app. The expected destination may
// load without a fresh document, but a different route is blocked.
func TestClientNavigation(t *testing.T) {
	p := newPage(newClient(t.Context(), &bytes.Buffer{}, strings.NewReader("")), "http://127.0.0.1:4173", "/menu", nil)
	p.frame = "main"
	p.pending = p.origin + "/options"
	// Try a navigation from one frame and check the destination against the approved path.
	navigate := func(frame, path string) error {
		return p.handle(message{Method: "Page.navigatedWithinDocument", Params: json.RawMessage(fmt.Sprintf(`{"frameId":%q,"url":%q}`, frame, p.origin+path))})
	}
	if navigate("child", "/options") == nil || navigate("main", "/other") == nil {
		t.Fatal("unapproved SPA transition")
	}
	if err := navigate("main", "/options"); err != nil {
		t.Fatal(err)
	}
	if !p.loaded || p.pending != "" || navigate("main", "/options") == nil {
		t.Fatal("transition was replayable")
	}
}
