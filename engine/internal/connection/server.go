package connection

// A five-minute loopback page lets the person at the keyboard make one decision.
// For example, following the link twice cannot run the same invoice check twice.
// See https://pkg.go.dev/net/http#Server and https://pkg.go.dev/crypto/rand#Text.

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// Only trusted markup and styles ship with the binary. For example, a folder
// named "A & B" passes through html/template as text, never as page markup.
// See https://pkg.go.dev/html/template and https://pkg.go.dev/embed.
//
//go:embed approval.gohtml
var markup string

// styles keeps the approval controls readable even with no network access.
//
//go:embed approval.css
var styles string

// screen renders both the review and the acknowledgement, with no external assets.
var screen = template.Must(template.New("review").Funcs(template.FuncMap{
	"step":     stepText,
	"optional": func(task plan.Task) bool { return !*task.Required },
	"styles":   func() template.CSS { return template.CSS(styles) },
}).Parse(markup))

var unavailable = errors.New("CONNECTION_UNAVAILABLE")

// session is private to one command. Only the random path printed by that
// process can show the review. A second tab cannot change a completed choice.
type session struct {
	page
	host, path string
	used       atomic.Bool
	decision   chan url.Values
}

// ServeHTTP accepts only a read or one same-origin form submission. In
// particular, opening a link, prefetching it or adding ?decision=approve
// cannot run a task. See https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Origin.
func (s *session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	site := r.Header.Get("Sec-Fetch-Site")
	origins := r.Header.Values("Origin")
	if r.Host != s.host || r.RequestURI != s.path || (site != "" && site != "none" && site != "same-origin") ||
		len(origins) > 1 || (len(origins) == 1 && origins[0] != "http://"+s.host) {
		http.Error(w, "Private review unavailable.", http.StatusNotFound)
		return
	}
	if s.used.Load() {
		http.Error(w, "This review has ended.", http.StatusGone)
		return
	}
	var values url.Values
	switch r.Method {
	case http.MethodGet:
		// This is a preview only. The runner receives no approval on GET.
	case http.MethodPost:
		if len(origins) != 1 || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			http.Error(w, "Use the original private review.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 512)
		if err := r.ParseForm(); err != nil || !s.valid(r.PostForm) {
			http.Error(w, "Review all required permissions or cancel. No access granted.", http.StatusBadRequest)
			return
		}
		if !s.used.CompareAndSwap(false, true) {
			http.Error(w, "This review has ended.", http.StatusGone)
			return
		}
		values = r.PostForm
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Use the private review form.", http.StatusMethodNotAllowed)
		return
	}

	var body bytes.Buffer
	data := struct {
		page
		Decision string
	}{s.page, values.Get("decision")}
	err := screen.Execute(&body, data)
	if err != nil {
		http.Error(w, "Review unavailable.", http.StatusInternalServerError)
	} else {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, err = w.Write(body.Bytes())
	}
	if err != nil {
		if values != nil || s.used.CompareAndSwap(false, true) {
			s.decision <- nil
		}
	} else if values != nil {
		s.decision <- values
	}
}

// ask closes the listener before handing control to the runner. Ctrl+C,
// expiry, output errors and a failed shutdown all leave the plan unapproved.
func ask(ctx context.Context, terminal io.Writer, p page) (url.Values, error) {
	wait, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var config net.ListenConfig
	listener, err := config.Listen(wait, "tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, unavailable
	}
	s := &session{
		page: p, host: listener.Addr().String(), path: "/" + rand.Text(),
		decision: make(chan url.Values, 1),
	}
	var open atomic.Int32
	server := http.Server{
		Handler: s, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxHeaderBytes: 8192,
		ConnState: func(conn net.Conn, state http.ConnState) {
			switch state {
			case http.StateNew:
				if open.Add(1) > 8 {
					if err := conn.Close(); err != nil {
						cancel()
					}
				}
			case http.StateClosed:
				open.Add(-1)
			}
		},
	}
	server.SetKeepAlivesEnabled(false)
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()

	var choice url.Values
	_, err = fmt.Fprintf(terminal, "Open this private link on this computer within five minutes. Do not share it.\nhttp://%s%s\nChoose Cancel or press Ctrl+C to stop.\n", s.host, s.path)
	if err == nil {
		select {
		case choice = <-s.decision:
		case <-wait.Done():
		case <-stopped:
			return nil, unavailable
		}
	}
	// Give the acknowledgement time to reach the browser, even on cancellation.
	drain, finish := context.WithTimeout(context.Background(), 6*time.Second)
	defer finish()
	if err := server.Shutdown(drain); err != nil {
		return nil, errors.Join(unavailable, server.Close())
	}
	if !errors.Is(<-stopped, http.ErrServerClosed) || err != nil {
		return nil, unavailable
	}
	if ctx.Err() != nil {
		return nil, errors.New("CONNECTION_CANCELLED")
	}
	if errors.Is(wait.Err(), context.DeadlineExceeded) {
		return nil, errors.New("CONNECTION_EXPIRED")
	}
	if wait.Err() != nil || choice == nil {
		return nil, unavailable
	}
	return choice, nil
}
