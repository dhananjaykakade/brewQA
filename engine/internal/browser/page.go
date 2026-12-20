package browser

// The browser asks BrewQA for each page and image. BrewQA checks the destination before
// supplying any bytes, including during navigation.
// See https://chromedevtools.github.io/devtools-protocol/

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

const (
	// maxResource caps a single file, such as a script, at two mebibytes.
	maxResource = 2 << 20
	// maxPage caps the combined bytes allowed for a page at eight mebibytes.
	maxPage = 8 << 20
	// pagePolicy restricts the page itself. For example, a form cannot submit data.
	pagePolicy = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'none'; base-uri 'none'; form-action 'none'; sandbox allow-scripts allow-same-origin"
)

// page tracks one document, its approved resources and how much has loaded. An extra image
// consumes part of the page allowance.
type page struct {
	*client
	target, origin, document, pending, frame string
	assets                                   map[string]string
	status, world, requests, bytes           int
	loaded                                   bool
	observe                                  bool
	journey                                  bool
	// errorTestID guards every step, including the first click after a page change.
	errorTestID string
	// guard holds the expected fingerprint for one action, such as Add milk.
	guard string
}

// newPage turns the reviewed file list into exact addresses. Permission for a menu script does
// not cover a similarly named folder.
func newPage(c *client, target, route string, assets []string) *page {
	// Chromium serializes the default HTTP port without :80. Keep the
	// original reviewed origin (including its port) for the Go transport.
	origin := strings.TrimSuffix(strings.TrimSuffix(target, "/"), ":80")
	p := &page{client: c, target: target, origin: origin, document: origin + route, assets: make(map[string]string)}
	for _, asset := range assets {
		p.assets[origin+asset] = asset
	}
	c.onEvent = p.handle
	return p
}

// open creates a tab under BrewQA’s control and begins watching requests before opening the
// page.
func (p *page) open() error {
	var target struct{ TargetID string }
	if err := p.call("Target.createTarget", params{"url": "about:blank"}, &target); err != nil {
		return err
	}
	var attached struct{ SessionID string }
	if err := p.call("Target.attachToTarget", params{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		return err
	}
	if attached.SessionID == "" {
		return errProtocol
	}
	p.session = attached.SessionID
	for _, method := range []string{"Page.enable", "Runtime.enable", "Log.enable", "Fetch.enable"} {
		if err := p.call(method, params{}, nil); err != nil {
			return err
		}
	}
	if p.observe {
		if err := p.configureViewport(); err != nil {
			return err
		}
	}
	var navigation struct{ FrameID, ErrorText string }
	if err := p.call("Page.navigate", params{"url": p.document}, &navigation); err != nil {
		return err
	}
	if navigation.ErrorText != "" || navigation.FrameID == "" {
		return problem{"ERROR", "NAVIGATION_FAILED"}
	}
	p.frame = navigation.FrameID
	return p.awaitDocument()
}

// awaitDocument waits for the expected page to finish loading and creates a separate space for
// inspections. A partially loaded screen is not ready.
func (p *page) awaitDocument() error {
	for !p.loaded || p.pending != "" {
		if _, err := p.next(); err != nil {
			return err
		}
	}
	var world struct{ ExecutionContextID int }
	if err := p.call("Page.createIsolatedWorld", params{"frameId": p.frame, "worldName": "brewqa"}, &world); err != nil {
		return err
	}
	if world.ExecutionContextID == 0 || p.status != 200 {
		return errProtocol
	}
	p.world = world.ExecutionContextID
	return nil
}

// handle responds to browser events. A router may set up history at the same URL, but a new
// address needs its own approval.
func (p *page) handle(m message) error {
	switch m.Method {
	case "Fetch.requestPaused":
		return p.request(m.Params)
	case "Page.loadEventFired":
		p.loaded = p.status == 200
	case "Page.navigatedWithinDocument":
		var change struct{ FrameID, URL, NavigationType string }
		if json.Unmarshal(m.Params, &change) != nil || p.frame == "" || p.frame != change.FrameID {
			return problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
		}
		// Routers can initialize history.state without changing the document.
		// This event cannot complete a load or consume a follow grant.
		if p.status == 200 && p.pending == "" && change.NavigationType == "historyApi" && change.URL == p.document {
			return nil
		}
		if p.pending == "" || p.pending != change.URL {
			return problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
		}
		p.document, p.pending, p.loaded = change.URL, "", true
	case "Page.windowOpen", "Page.javascriptDialogOpening":
		return problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
	case "Runtime.exceptionThrown":
		return problem{"FAIL", "PAGE_EXCEPTION"}
	case "Runtime.consoleAPICalled":
		var event struct{ Type string }
		if json.Unmarshal(m.Params, &event) != nil {
			return errProtocol
		}
		if event.Type == "error" || event.Type == "assert" {
			return problem{"FAIL", "CONSOLE_ERROR"}
		}
	case "Log.entryAdded":
		var event struct {
			Entry struct{ Source, Level string }
		}
		if json.Unmarshal(m.Params, &event) != nil {
			return errProtocol
		}
		if event.Entry.Source == "security" && event.Entry.Level == "error" {
			return problem{"BLOCKED", "BROWSER_POLICY_DENIED"}
		}
	case "Inspector.targetCrashed", "Inspector.detached":
		return errProtocol
	}
	return nil
}

// request decides whether a requested document, script, stylesheet or image can be served. A
// redirect stops the check before another address is contacted.
// Chromium never continues a request on the wire. Fulfill only exact reviewed
// paths with fresh, credential-free responses from the shared Go transport.
func (p *page) request(raw json.RawMessage) error {
	var req struct {
		RequestID, ResourceType, FrameID string
		Request                          struct{ URL, Method string }
	}
	if json.Unmarshal(raw, &req) != nil || req.RequestID == "" {
		return errProtocol
	}
	p.requests++
	if p.requests > 32 || req.Request.Method != http.MethodGet {
		return problem{"BLOCKED", "BROWSER_REQUEST_DENIED"}
	}
	doc := req.ResourceType == "Document"
	path, asset := p.assets[req.Request.URL]
	switch {
	case doc && p.status == 0 && req.Request.URL == p.document:
		path = strings.TrimPrefix(p.document, p.origin)
	case doc && p.status == 200 && p.frame != "" && req.FrameID == p.frame && p.pending != "" && req.Request.URL == p.pending:
		p.document, p.pending, p.loaded = p.pending, "", false
		path = strings.TrimPrefix(p.document, p.origin)
	case asset && p.status == 200 && (req.ResourceType == "Script" || req.ResourceType == "Stylesheet" || req.ResourceType == "Image"):
	case req.ResourceType == "Other" && req.Request.URL == p.origin+"/favicon.ico":
		// Chromium requests a default icon even if the app declared none.
		return p.send("Fetch.fulfillRequest", params{"requestId": req.RequestID, "responseCode": 204})
	default:
		return problem{"BLOCKED", "BROWSER_REQUEST_DENIED"}
	}
	resp, err := httpcheck.Get(p.ctx, p.target, path)
	if err != nil {
		return problem{"ERROR", "HTTP_UNAVAILABLE"}
	}
	if doc {
		p.status = resp.StatusCode
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResource+1))
	closeErr := resp.Body.Close()
	if err != nil || closeErr != nil {
		return problem{"ERROR", "HTTP_UNAVAILABLE"}
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return problem{"BLOCKED", "REDIRECT_DENIED"}
	}
	if resp.StatusCode != 200 {
		if doc {
			return problem{"FAIL", "STATUS_MISMATCH"}
		}
		return problem{"FAIL", "ASSET_UNAVAILABLE"}
	}
	p.bytes += len(body)
	if len(body) > maxResource || p.bytes > maxPage {
		return problem{"BLOCKED", "BROWSER_RESOURCE_LIMIT"}
	}
	contentType := resp.Header.Get("Content-Type")
	kind, _, err := mime.ParseMediaType(contentType)
	if err != nil || !allowedType(req.ResourceType, kind) || resp.Header.Get("Content-Disposition") != "" {
		return problem{"BLOCKED", "BROWSER_CONTENT_DENIED"}
	}
	headers := []params{{"name": "Content-Type", "value": contentType}, {"name": "X-Content-Type-Options", "value": "nosniff"}}
	if doc {
		for _, policy := range append(resp.Header.Values("Content-Security-Policy"), pagePolicy) {
			headers = append(headers, params{"name": "Content-Security-Policy", "value": policy})
		}
	}
	return p.send("Fetch.fulfillRequest", params{"requestId": req.RequestID, "responseCode": 200, "responseHeaders": headers, "body": base64.StdEncoding.EncodeToString(body)})
}

// allowedType matches the type of file requested to the type returned. For example, an HTML
// error page cannot be used as a JavaScript file.
func allowedType(resource, kind string) bool {
	switch resource {
	case "Document":
		return kind == "text/html"
	case "Script":
		return kind == "application/javascript" || kind == "text/javascript"
	case "Stylesheet":
		return kind == "text/css"
	case "Image":
		return kind == "image/png" || kind == "image/jpeg" || kind == "image/webp" || kind == "image/gif"
	}
	return false
}
