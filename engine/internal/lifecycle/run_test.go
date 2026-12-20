package lifecycle

// This test uses a temporary Node script that deliberately keeps running, allowing cleanup and
// timeout behavior to be checked safely.

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestBoundedProcess changes the file after preparation and verifies the original program still
// times out. It also checks that cancellation leaves no tracked app.
func TestBoundedProcess(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	source := []byte("if(process.argv[2]!=='fixture')process.exit(7);setInterval(()=>{},1000);")
	if err := root.WriteFile("entry.mjs", source, 0600); err != nil {
		t.Fatal(err)
	}
	command := Command{"entry.mjs", fmt.Sprintf("%x", sha256.Sum256(source)), []string{"fixture"}}
	commands := map[string]Command{"task": command}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	target := "http://" + l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(root, target, "node", commands); err == nil {
		t.Fatal("allowed PATH resolution")
	}
	runner, err := Prepare(root, target, node, commands)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("entry.mjs", []byte("process.exit(0)"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	build := runner.Build(ctx, "task")
	cancel()
	if build.Code != "BUILD_TIMEOUT" || build.ExitCode != nil {
		t.Fatal(build)
	}
	ctx, cancel = context.WithTimeout(t.Context(), 350*time.Millisecond)
	start := runner.Start(ctx, "task", "/ready")
	cancel()
	if start.Code != "START_TIMEOUT" || runner.app != nil {
		t.Fatal(start)
	}
	ctx, cancel = context.WithCancel(t.Context())
	timer := time.AfterFunc(100*time.Millisecond, cancel)
	start = runner.Start(ctx, "task", "/ready")
	timer.Stop()
	cancel()
	if start.Code != "CANCELLED" || runner.app != nil {
		t.Fatal(start)
	}
	for _, entry := range []string{"../entry.mjs", "node_modules/entry.mjs", "/entry.mjs", "entry.js", "a;entry.mjs"} {
		bad := command
		bad.Entry = entry
		if bad.Valid() {
			t.Error(entry)
		}
	}
	for _, arg := range []string{"../other", "/tmp", "$(bad)", "x && y", "a:b"} {
		bad := command
		bad.Args = []string{arg}
		if bad.Valid() {
			t.Error(arg)
		}
	}
}
