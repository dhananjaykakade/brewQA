package main

// These tests check the measuring tool itself. A failed test must remain a failure even when it
// finished very quickly.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"runtime"
	"sync/atomic"
	"testing"
)

// TestBatch checks a batch for the correct version, plan fingerprint and usable measurements
// from every trial.
func TestBatch(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, dir)
	}
	got, err := run(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if got.GoVersion != runtime.Version() || !regexp.MustCompile("^[a-f0-9]{64}$").MatchString(got.PlanHash) || len(got.Trials) != 5 {
		t.Fatalf("bad batch: %+v", got)
	}
	for i, sample := range got.Trials {
		if sample.Error != "" || sample.DiscoveryNS <= 0 || sample.FirstResultNS <= 0 ||
			sample.SuiteNS < sample.FirstResultNS || sample.ReportNS <= 0 || sample.AllocatedBytes == 0 {
			t.Fatalf("trial %d: %+v", i, sample)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("temporary files remain: %v, %v", entries, err)
	}
}

// TestTrialFailures forces failures at different stages, such as discovery and saving, to
// verify that the recorded reason identifies the right stage.
func TestTrialFailures(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case requests.Add(1) == 1:
			w.WriteHeader(http.StatusInternalServerError)
		case r.URL.Path == "/":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	req, err := fixture(root, server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if sample := measure(ctx, root, req); sample.Error != "CANCELLED" || requests.Load() != 0 {
		t.Fatalf("cancelled: %+v", sample)
	}
	if sample := measure(t.Context(), root, req); sample.Error != "SUITE_FAILED" || requests.Load() != 1 || sample.ReportNS != 0 {
		t.Fatalf("unexpected HTTP failure or dependent request: %+v", sample)
	}
	if err := root.WriteFile(".brewqa", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if sample := measure(t.Context(), root, req); sample.Error != "REPORT_FAILED" || requests.Load() != 3 {
		t.Fatalf("blocked publication: %+v", sample)
	}
	if err := root.WriteFile(req.File, []byte("private invalid input"), 0600); err != nil {
		t.Fatal(err)
	}
	if sample := measure(t.Context(), root, req); sample.Error != "SUITE_FAILED" || requests.Load() != 3 || sample.FirstResultNS != 0 {
		t.Fatalf("invalid plan: %+v", sample)
	}
	if err := root.Remove("app/page.tsx"); err != nil {
		t.Fatal(err)
	}
	if sample := measure(t.Context(), root, req); sample.Error != "DISCOVERY_FAILED" || sample.SuiteNS != 0 {
		t.Fatalf("missing page: %+v", sample)
	}
}
