package connection

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// example loads a real shared plan. For example, the form example has a submit
// step, whereas the greeting only needs permission for a fresh browser.
func example(t *testing.T, file string) (plan.Request, plan.Review) {
	t.Helper()
	req := plan.Request{Root: "../../..", File: "packages/contracts/examples/" + file + ".json"}
	r, err := plan.Load(req.Root, req.File)
	if err != nil {
		t.Fatal(err)
	}
	req.Target = r.Plan.Target
	if r.Plan.Profile == "americano" {
		req.Browser = "chrome"
	}
	return req, r
}

// TestRequiredAccess proves that every listed grant is enforced and no unrelated
// access can be added. For example, a screenshot requires two separate choices.
func TestRequiredAccess(t *testing.T) {
	for file, keys := range map[string]string{
		"espresso-dependencies.v1": "visit",
		"americano-browser.v1.1":   "visit browser",
		"americano-visual.v1.4":    "visit browser capture save",
		"americano-forms.v1.5":     "visit browser submit",
		"americano-workflow.v1.7":  "visit browser",
	} {
		t.Run(file, func(t *testing.T) {
			req, review := example(t, file)
			p, err := preview(req, review)
			if err != nil {
				t.Fatal(err)
			}
			for i, id := range review.Order {
				if p.Tasks[i].ID != id {
					t.Fatal("incorrect execution order")
				}
			}
			choices := url.Values{"decision": {"approve"}}
			for _, key := range strings.Fields(keys) {
				choices.Set(key, "yes")
			}
			if !p.valid(choices) {
				t.Fatal("all required grants were supplied")
			}
			for _, key := range strings.Fields(keys) {
				choices.Del(key)
				if p.valid(choices) {
					t.Fatal("missing", key)
				}
				choices.Set(key, "yes")
			}
			choices.Set("save", "yes")
			if !p.valid(choices) {
				t.Fatal("save should be available")
			}
			choices.Set("write", "yes")
			if p.valid(choices) {
				t.Fatal("accepted unlisted write permission")
			}
		})
	}
}

// TestRetestPermissions excludes unselected actions. Rechecking the delivery
// fields needs a fresh browser, but only the confirmation step submits a form.
func TestRetestPermissions(t *testing.T) {
	req, review := example(t, "americano-forms.v1.5")
	req.RetestOf, req.Only = strings.Repeat("a", 32), []string{"delivery"}
	review.Order = req.Only
	p, err := preview(req, review)
	if err != nil || len(p.Tasks) != 1 || p.Total != 2 {
		t.Fatal("unexpected selection", err)
	}
	choices := url.Values{"decision": {"approve"}, "visit": {"yes"}, "browser": {"yes"}}
	if !p.valid(choices) {
		t.Fatal("asked for unrelated permissions")
	}
	choices.Set("submit", "yes")
	if p.valid(choices) {
		t.Fatal("unexpected submit grant")
	}
}

// TestWrongScope never offers an approval page for a different port, browser
// path or a recording that needs its own guided visit.
func TestWrongScope(t *testing.T) {
	for _, file := range []string{"americano-app.v1.3", "americano-recording.v1.8"} {
		req, review := example(t, file)
		if _, err := preview(req, review); err == nil || err.Error() != "CONNECTION_SCOPE_DENIED" {
			t.Fatal(file, err)
		}
	}
	req, review := example(t, "americano-browser.v1.1")
	for _, name := range []string{"", "private/browser"} {
		req.Browser = name
		if _, err := preview(req, review); err == nil {
			t.Fatal("accepted missing or unknown browser")
		}
	}
	req, review = example(t, "espresso-dependencies.v1")
	req.Browser = "chrome"
	if _, err := preview(req, review); err == nil {
		t.Fatal("unrequested browser")
	}
	req.Browser = ""
	req.Target += "1"
	if _, err := preview(req, review); err == nil {
		t.Fatal("changed address")
	}
}

// TestPrivateForm checks the page itself, including escaped display text,
// unexpected request data and simultaneous clicks in two tabs.
func TestPrivateForm(t *testing.T) {
	req, r := example(t, "espresso-dependencies.v1")
	req.Root = "Sam <script> & café"
	p, err := preview(req, r)
	if err != nil {
		t.Fatal(err)
	}
	s := session{page: p, host: "127.0.0.1:5000", path: "/one-review", decision: make(chan url.Values, 1)}
	origin := "http://" + s.host
	request := func(method, path, body string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = s.host
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return req
	}
	send := func(r *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	get := send(request("GET", s.path, ""))
	text := get.Body.String()
	if get.Code != 200 || get.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(get.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") ||
		strings.Contains(text, "<script>") || strings.Contains(text, " checked") {
		t.Fatal("unsafe or preapproved page")
	}
	for _, want := range []string{"Sam &lt;script&gt; &amp; café", req.Target, req.File, r.Hash, "/brewqa-missing-page", "404", "Cancel"} {
		if !strings.Contains(text, want) {
			t.Fatal("missing", want)
		}
	}
	body := "decision=approve&visit=yes"
	post := func() *http.Request { return request("POST", s.path, body) }
	host, foreign, missing, cross, wrongType := post(), post(), post(), post(), post()
	host.Host = "localhost:5000"
	foreign.Header.Set("Origin", "https://example.invalid")
	foreignPreview := request("GET", s.path, "")
	foreignPreview.Header.Set("Origin", "https://example.invalid")
	missing.Header.Del("Origin")
	cross.Header.Set("Sec-Fetch-Site", "cross-site")
	wrongType.Header.Set("Content-Type", "text/plain")
	for _, invalid := range []*http.Request{
		host, foreign, foreignPreview, missing, cross, wrongType, request("GET", "/", ""), request("PUT", s.path, body),
		request("POST", s.path+"?visit=yes", body), request("POST", s.path, "decision=approve"),
		request("POST", s.path, body+"&target=anything"), request("POST", s.path, body+"&visit=yes"),
		request("POST", s.path, body+"&decision=cancel"), request("POST", s.path, body+strings.Repeat("&", 640)),
	} {
		if w := send(invalid); w.Code < 400 || strings.Contains(w.Body.String(), r.Hash) {
			t.Fatal("invalid request accepted")
		}
	}
	if len(s.decision) != 0 {
		t.Fatal("a preview or rejected request granted access")
	}
	var wins atomic.Int32
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			if send(post()).Code == 200 {
				wins.Add(1)
			}
		})
	}
	group.Wait()
	if wins.Load() != 1 || len(s.decision) != 1 || send(post()).Code != http.StatusGone {
		t.Fatal("not single-use")
	}
}
