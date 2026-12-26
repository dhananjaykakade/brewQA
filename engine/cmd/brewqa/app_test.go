package main

// Use a disposable café app to test startup, login, checks and cleanup together.

import (
	"bytes"
	"crypto/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// appFixture copies the example app and prepares a reviewed plan in a temporary directory. The
// test can build a menu there without editing the original.
func appFixture(t *testing.T) (string, string, []string) {
	t.Helper()
	dir := t.TempDir()
	app := filepath.Join(dir, "fixtures", "app")
	if err := os.MkdirAll(app, 0700); err != nil {
		t.Fatal(err)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	target := "http://" + address
	// Copy one sample file so test writes stay inside the temporary workspace.
	copyFixture := func(from, to string) {
		data, err := os.ReadFile(filepath.Join("../../..", from))
		if err != nil {
			t.Fatal(err)
		}
		if to == "plan.json" {
			data = bytes.Replace(data, []byte("http://127.0.0.1:4174"), []byte(target), 1)
		}
		if err := os.WriteFile(filepath.Join(dir, to), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	copyFixture("packages/contracts/examples/americano-app.v1.3.json", "plan.json")
	for _, file := range []string{"build.mjs", "server.mjs", "identity.mjs", "menu.json"} {
		copyFixture("fixtures/app/"+file, "fixtures/app/"+file)
	}
	t.Setenv("BREWQA_TEST_USER", "private-input-"+rand.Text())
	t.Setenv("BREWQA_TEST_PASSWORD", "private-input-"+rand.Text())
	setup := exec.CommandContext(t.Context(), node, filepath.Join(app, "identity.mjs"))
	if err := setup.Run(); err != nil {
		t.Fatal(err)
	}
	preview := invokeJSON(t, 0, "plan", "--root", dir, "--plan", "plan.json")
	if !strings.Contains(preview.planText(), "X-Fixture") || !strings.Contains(preview.planText(), "server.mjs") {
		t.Fatal("incomplete approval preview")
	}
	args := []string{"test", "--root", dir, "--plan", "plan.json", "--target", target, "--profile", "americano", "--approve", preview.Review.Hash, "--node", node, "--save", "--allow-build", "--allow-start", "--allow-auth", "--allow-write"}
	return dir, address, args
}

// TestAppLifecycleAndRetest checks the complete journey and a repeat visit. A retest must still
// set up the app it needs.
func TestAppLifecycleAndRetest(t *testing.T) {
	dir, address, args := appFixture(t)
	for _, missing := range []string{"--allow-build", "--allow-start", "--allow-auth", "--allow-write"} {
		i := slices.Index(args, missing)
		denied := invokeJSON(t, 2, slices.Delete(slices.Clone(args), i, i+1)...)
		if denied.Error != "ACTION_APPROVAL_REQUIRED" {
			t.Fatal(denied)
		}
	}
	t.Run("missing identity", func(t *testing.T) {
		t.Setenv("BREWQA_TEST_PASSWORD", "")
		if got := invokeJSON(t, 2, args...); got.Error != "TEST_IDENTITY_REQUIRED" {
			t.Fatal(got)
		}
	})
	for _, path := range []string{".brewqa", "fixtures/app/.brewqa/menu.mjs"} {
		if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
			t.Fatal("side effect before approval")
		}
	}
	first := invokeJSON(t, 0, args...)
	rows := first.Report.Results
	if len(rows) != 8 || rows[0].ExitCode == nil || *rows[0].ExitCode != 0 || rows[2].Actual != 401 || rows[5].Actual != 200 || rows[7].Actual != 401 || !strings.Contains(first.planText(), "received exit 0") {
		t.Fatal(rows)
	}
	release := invokeJSON(t, 2, "readiness", "--root", dir, "--plan", "plan.json", "--run", first.Report.RunID).Readiness
	if len(release.Checked) != 8 || release.Checked[0].Area != "Build" || release.Checked[1].Area != "Startup" || strings.Contains(release.Text(), address) {
		t.Fatal("offline review lost the build, startup or API evidence")
	}
	for _, name := range []string{"summary.json", "events.jsonl", "report.html"} {
		data, err := os.ReadFile(filepath.Join(dir, ".brewqa", "runs", first.Report.RunID, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"private-input", "decaf", "X-Fixture", "sid=", "server.mjs", address} {
			if bytes.Contains(data, []byte(secret)) {
				t.Fatal("unexpected input in evidence", name)
			}
		}
		if name == "report.html" && !bytes.Contains(data, []byte("Exit 0")) {
			t.Fatal("missing exit code")
		}
	}
	retry := append(slices.Clone(args), "--run", first.Report.RunID, "--only", "read")
	retry[0] = "retest"
	rerun := invokeJSON(t, 0, retry...).Report
	if len(rerun.Results) != 6 || rerun.Results[0].Kind != "build" || rerun.Results[3].Kind != "login" || rerun.Results[5].ID != "read" {
		t.Fatal(rerun)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("app was not stopped", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if name := os.Getenv("BREWQA_TEST_BROWSER"); name != "" {
		t.Run("offline readiness after three plans", func(t *testing.T) {
			checkCombinedReadiness(t, dir, name, first.Report.RunID)
		})
	}
}

// TestAppRejectionsAndCleanup checks denied actions and cleanup. A request to build the app
// without permission must stop before the build runs.
func TestAppRejectionsAndCleanup(t *testing.T) {
	dir, address, args := appFixture(t)
	app := filepath.Join(dir, "fixtures", "app")
	t.Setenv("BREWQA_TEST_PASSWORD", rand.Text())
	bad := invokeJSON(t, 1, args...).Report.Results
	if bad[3].Code != "STATUS_MISMATCH" || bad[3].Actual != 401 || bad[4].Code != "PREREQUISITE_FAILED" {
		t.Fatal(bad)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	occupied := invokeJSON(t, 2, args...).Report.Results
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if occupied[1].Code != "TARGET_BUSY" || occupied[2].Outcome != "BLOCKED" {
		t.Fatal(occupied)
	}
	if err := os.WriteFile(filepath.Join(app, "menu.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	broken := invokeJSON(t, 1, args...).Report.Results
	if broken[0].Code != "BUILD_FAILED" || broken[0].ExitCode == nil || *broken[0].ExitCode == 0 || broken[1].Code != "PREREQUISITE_FAILED" {
		t.Fatal(broken)
	}
	if err := os.WriteFile(filepath.Join(app, "server.mjs"), []byte("// modified"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := invokeJSON(t, 2, args...); got.Error != "COMMAND_DIGEST_MISMATCH" {
		t.Fatal(got)
	}
}
