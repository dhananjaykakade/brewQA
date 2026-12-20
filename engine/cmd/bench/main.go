// Command bench measures one cold and four warm iterations of a fixed local fixture.
package main

// A benchmark repeats one known task to measure its cost. The first trial includes fresh
// startup conditions and the following four reuse the same worker.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/discovery"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// batch groups five trials with their software versions and plan fingerprint so results can be
// traced to one setup.
type batch struct {
	GoVersion      string   `json:"goVersion"`
	BrowserVersion string   `json:"browserVersion,omitempty"`
	PlanHash       string   `json:"planSha256"`
	Trials         [5]trial `json:"trials"`
}

// trial records one attempt, including time to first result and any failure code. A failed
// attempt must remain visible.
type trial struct {
	*usage
	product        string
	DiscoveryNS    int64  `json:"discoveryNs"`
	FirstResultNS  int64  `json:"firstResultNs"`
	SuiteNS        int64  `json:"suiteNs"`
	ReportNS       int64  `json:"reportNs"`
	AllocatedBytes uint64 `json:"allocatedBytes"`
	Error          string `json:"error,omitempty"`
}

// main checks the command line, runs the benchmark and writes the result for the JavaScript
// summary tool.
func main() {
	name, ok := browserChoice(os.Args[1:])
	if !ok {
		fmt.Fprintln(os.Stderr, "Usage: bench [--browser chrome|chromium|edge]")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	result, err := run(ctx, name)
	stop()
	if err != nil || json.NewEncoder(os.Stdout).Encode(result) != nil {
		fmt.Fprintln(os.Stderr, "Benchmark worker failed.")
		os.Exit(1)
	}
}

// browserChoice accepts a supported browser selection or no arguments for the basic page
// checks.
func browserChoice(args []string) (string, bool) {
	if len(args) == 0 {
		return "", true
	}
	if len(args) == 2 && args[0] == "--browser" && browser.Supported(args[1]) {
		return args[1], true
	}
	return "", false
}

// run sets up a temporary project and server, measures five trials and closes the resources
// even when a trial fails.
func run(ctx context.Context, name string) (out batch, err error) {
	budget := 45 * time.Second
	if name != "" {
		budget = 95 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	dir, err := os.MkdirTemp("", "brewqa-bench-")
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name != "" {
			serveGreeting(w, r)
			return
		}
		switch r.Method + " " + r.RequestURI {
		case "GET /":
			w.WriteHeader(http.StatusOK)
		case "GET /brewqa-missing-page":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	server.Config.ReadTimeout = 5 * time.Second
	server.Config.WriteTimeout = 5 * time.Second
	server.Start()
	defer server.Close()

	req, err := fixture(root, server.URL, name)
	if err != nil {
		return out, err
	}
	out.GoVersion, out.PlanHash = runtime.Version(), req.Approved
	for i := range out.Trials {
		out.Trials[i] = measure(ctx, root, req)
		if product := out.Trials[i].product; product != "" && out.Trials[i].Error == "" {
			if out.BrowserVersion != "" && out.BrowserVersion != product {
				return out, errors.New("browser version changed during measurement")
			}
			out.BrowserVersion = product
		}
	}
	return out, nil
}

// fixture creates the exact plan for this test. The standard version expects a home page and an
// intentionally missing page.
func fixture(root *os.Root, target, name string) (plan.Request, error) {
	required := true
	doc := plan.Document{
		SchemaVersion: "1.0", ID: "preview-smoke", Target: target, Profile: "espresso",
		Tasks: []plan.Task{
			{ID: "home", Kind: "http", Method: "GET", Path: "/", Expect: httpcheck.Expectation{Status: 200},
				TimeoutMS: 5000, DependsOn: []string{}, Required: &required},
			{ID: "missing-page", Kind: "http", Method: "GET", Path: "/brewqa-missing-page", Expect: httpcheck.Expectation{Status: 404},
				TimeoutMS: 3000, DependsOn: []string{"home"}, Required: &required},
		},
	}
	if name != "" {
		doc = greetingPlan(target)
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return plan.Request{}, err
	}
	// Pin the in-memory fixture before writing. Never grant a digest read from disk.
	req := plan.Request{File: "plan.json", Target: target, Profile: doc.Profile, Browser: name, Approved: fmt.Sprintf("%x", sha256.Sum256(data))}
	if err := root.Mkdir("app", 0700); err != nil {
		return plan.Request{}, err
	}
	if err := root.WriteFile("package.json", []byte(`{"dependencies":{"next":"16.0.0"}}`), 0600); err != nil {
		return plan.Request{}, err
	}
	if err := root.WriteFile("app/page.tsx", []byte("export default function Page() { return null }"), 0600); err != nil {
		return plan.Request{}, err
	}
	if err := root.WriteFile(req.File, data, 0600); err != nil {
		return plan.Request{}, err
	}
	review, err := plan.LoadRoot(root, req.File)
	if err != nil {
		return plan.Request{}, err
	}
	if review.Hash != req.Approved {
		return plan.Request{}, errors.New("unexpected fixture digest")
	}
	return req, nil
}

// measure times discovery, test execution and report writing separately. A successful check
// followed by a failed save is marked REPORT_FAILED.
func measure(parent context.Context, root *os.Root, req plan.Request) (t trial) {
	budget := 15 * time.Second
	if req.Browser != "" {
		budget += 3 * time.Second // Leave time for browser shutdown and evidence publication.
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	defer func() {
		runtime.ReadMemStats(&after)
		t.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
		if ctx.Err() != nil {
			t.Error = "CANCELLED"
		}
	}()

	elapsed := startTimer()
	project, err := discovery.Inspect(ctx, root)
	t.DiscoveryNS = elapsed()
	if err != nil || t.DiscoveryNS == 0 || project.Framework != "Next.js" || len(project.Routes) != 1 ||
		project.Routes[0] != (discovery.Route{Path: "/", Kind: "page"}) {
		t.Error = "DISCOVERY_FAILED"
		return t
	}

	if req.Browser != "" {
		beforeCPU, err := runnerCPU()
		if err != nil {
			t.Error = "RESOURCE_FAILED"
			return t
		}
		// Record the browser and its helpers before shutdown removes the processes.
		req.SampleBrowser = func(product string, browserProcess browser.Process, children []browser.Process) error {
			snapshot, err := sampleUsage(beforeCPU, browserProcess, children)
			if err != nil {
				t.Error = "RESOURCE_FAILED"
				return err
			}
			t.product, t.usage = product, snapshot
			return nil
		}
	}
	elapsed = startTimer()
	report, err := plan.RunRoot(ctx, root, req, func(row evidence.TaskResult) {
		if row.ID == "home" || row.ID == "greeting" {
			t.FirstResultNS = elapsed()
		}
		if row.Code == "BROWSER_MISSING" {
			t.Error = "BROWSER_MISSING"
		}
	})
	t.SuiteNS = elapsed()
	if t.Error != "" {
		return t
	}
	if err != nil || report.Verdict != plan.Passed || report.Hash != req.Approved || t.FirstResultNS == 0 ||
		t.SuiteNS < t.FirstResultNS || !t.expected(report.Results, req.Browser) {
		t.Error = "SUITE_FAILED"
		return t
	}

	elapsed = startTimer()
	err = publish(root, &report)
	t.ReportNS = elapsed()
	if err != nil || t.ReportNS == 0 {
		t.Error = "REPORT_FAILED"
	}
	return t
}

// expected checks the results against the built-in example. The missing page must actually
// return 404 for that trial to count.
func (t trial) expected(rows []evidence.TaskResult, name string) bool {
	if name != "" {
		return t.usage != nil && len(rows) == 1 && rows[0].ID == "greeting" &&
			rows[0].Browser == name && rows[0].Steps == 3 && rows[0].Actual == 200
	}
	return len(rows) == 2 && rows[0].ID == "home" && rows[0].Actual == 200 &&
		rows[1].ID == "missing-page" && rows[1].Actual == 404
}

// publish writes the report through the same local storage path as an ordinary run so its
// timing includes that work.
func publish(root *os.Root, report *evidence.Report) (err error) {
	writer, err := evidence.Begin(root, report.Hash, "")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, writer.Close()) }()
	for _, row := range report.Results {
		if err := writer.Record(row); err != nil {
			return err
		}
	}
	return writer.Finish(report, "benchmark")
}
