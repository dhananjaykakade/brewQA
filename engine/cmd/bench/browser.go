package main

// This benchmark opens a tiny local page and measures the same greeting every time. The name
// and expected reply are fixed so different runs are comparable.

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// greetingHTML contains the whole test page. Its input holds the visitor's name and its button
// becomes available after typing a nonblank name.
// The page, its actions and the expected value are fixed in the worker.
// Only the ephemeral loopback origin changes across batches.
const greetingHTML = `<!doctype html><meta charset="utf-8"><link rel="icon" href="data:,">
<label>Name <input data-testid="name" autocomplete="off"></label>
<button data-testid="greet" type="button" disabled>Say hello</button>
<p data-testid="result"></p>
<script>
const input = document.querySelector('input');
const button = document.querySelector('button');
input.oninput = event => { button.disabled = !event.isTrusted || !input.value.trim() };
button.onclick = event => {
  if (event.isTrusted) document.querySelector('p').textContent = 'Hello, ' + input.value + '!';
};
</script>`

// serveGreeting serves just the home page. A request for another route gets a 400 response so
// unexpected visits are visible.
func serveGreeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.RequestURI != "/" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(greetingHTML))
}

// greetingPlan builds a three-step check that types Sam, presses the button and expects “Hello,
// Sam!”.
func greetingPlan(target string) plan.Document {
	required, name, want := true, "Sam", "Hello, Sam!"
	return plan.Document{
		SchemaVersion: "1.1", ID: "benchmark-greeting", Target: target, Profile: "americano",
		Tasks: []plan.Task{{
			ID: "greeting", Kind: "browser", Method: "GET", Path: "/", Expect: httpcheck.Expectation{Status: 200},
			TimeoutMS: 15000, DependsOn: []string{}, Required: &required,
			Steps: []browser.Step{
				{Action: "fill", TestID: "name", Value: &name},
				{Action: "click", TestID: "greet"},
				{Action: "expectText", TestID: "result", Value: &want},
			},
		}},
	}
}

// usage captures processor time and memory figures for one trial. The runner and its browser
// are reported separately.
type usage struct {
	RunnerCPU   int64 `json:"runnerCpuNs"`
	RunnerRSS   int64 `json:"runnerRssBytes"`
	BrowserCPU  int64 `json:"browserCpuNs"`
	BrowserRSS  int64 `json:"browserRssBytes"`
	ChildrenCPU int64 `json:"childrenCpuNs"`
	ChildrenRSS int64 `json:"childrenRssBytes"`
	ChildCount  int   `json:"childCount"`
}

// sampleUsage checks each process in the browser sample and adds the readings. A missing
// reading makes the sample unusable.
// Take one snapshot before the browser exits. A partial sum would silently
// understate memory, so losing any reported process invalidates the sample.
func sampleUsage(beforeCPU int64, root browser.Process, children []browser.Process) (*usage, error) {
	afterCPU, err := runnerCPU()
	if err != nil {
		return nil, err
	}
	if afterCPU < beforeCPU {
		return nil, errors.New("runner CPU counter decreased")
	}
	u := usage{RunnerCPU: afterCPU - beforeCPU, BrowserCPU: root.CPU.Nanoseconds(), ChildCount: len(children)}
	if u.RunnerRSS, err = residentBytes(os.Getpid()); err != nil {
		return nil, err
	}
	if u.BrowserRSS, err = residentBytes(root.PID); err != nil {
		return nil, err
	}
	for _, child := range children {
		rss, err := residentBytes(child.PID)
		if err != nil {
			return nil, err
		}
		u.ChildrenRSS += rss
		u.ChildrenCPU += child.CPU.Nanoseconds()
	}
	return &u, nil
}
