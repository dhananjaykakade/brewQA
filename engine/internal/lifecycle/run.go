package lifecycle

// BrewQA can build and start an explicitly reviewed local app. For example, it checks the
// chosen port before starting a preview and stops its own process at the end.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// process tracks a command, its completion signal and the way to stop it. A timeout can trigger
// cleanup while the program is still running.
type process struct {
	done chan struct{}
	cmd  *exec.Cmd
	stop func() error
	err  error
}

// address takes the local host and port from the reviewed target. It translates localhost to
// 127.0.0.1.
func (r *Runner) address() (string, string) {
	// Prepare already validated this exact origin.
	u, _ := url.Parse(r.target)
	host := u.Hostname()
	if host == "localhost" {
		host = "127.0.0.1"
	}
	return host, u.Port()
}

// launch rechecks the directory and sends the saved program to Node with a limited environment.
// An unknown command ID cannot start a program.
func (r *Runner) launch(id string) (*process, error) {
	src, ok := r.scripts[id]
	if !ok {
		return nil, errScript
	}
	actual, err := os.Stat(src.dir)
	if err != nil || !os.SameFile(src.info, actual) {
		return nil, errScript
	}
	host, port := r.address()
	cmd := exec.Command(r.node, append([]string{"--input-type=module", "-"}, src.args...)...)
	cmd.Dir = src.dir
	cmd.Env = []string{"HOST=" + host, "PORT=" + port, "NODE_ENV=production", "PATH=" + filepath.Dir(r.node)}
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
	}
	configure(cmd)
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, errors.Join(err, input.Close())
	}
	stop, err := own(cmd)
	if err != nil {
		return nil, errors.Join(err, cmd.Process.Kill(), input.Close(), cmd.Wait())
	}
	p := &process{done: make(chan struct{}), cmd: cmd, stop: stop}
	go func() {
		defer close(p.done)
		_, writeErr := io.Copy(input, bytes.NewReader(src.source))
		p.err = errors.Join(writeErr, input.Close(), cmd.Wait())
	}()
	return p, nil
}

// close stops the owned processes and waits briefly for completion. A stalled cleanup reports
// CLEANUP_TIMEOUT.
func (p *process) close() error {
	err := p.stop()
	if err != nil {
		err = errors.Join(err, p.cmd.Process.Kill())
	}
	select {
	case <-p.done:
		return err
	case <-time.After(3 * time.Second):
		return errors.New("CLEANUP_TIMEOUT")
	}
}

// Close releases the app started by this runner. A suite that never started an app has nothing
// to stop.
func (r *Runner) Close() error {
	if r.app == nil {
		return nil
	}
	p := r.app
	r.app = nil
	return p.close()
}

// Alive checks whether the tracked app has exited so a later test can detect an unexpected
// shutdown.
func (r *Runner) Alive() bool {
	if r.app == nil {
		return true
	}
	select {
	case <-r.app.done:
		return false
	default:
		return true
	}
}

// timeout distinguishes a user's cancellation from a deadline, such as a build taking too long.
func timeout(ctx context.Context, code string) string {
	if errors.Is(ctx.Err(), context.Canceled) {
		return "CANCELLED"
	}
	return code
}

// Build waits for the reviewed build to finish and records the exit code. A nonzero exit fails
// the build.
func (r *Runner) Build(ctx context.Context, id string) (result httpcheck.Result) {
	started := time.Now()
	defer func() { result.DurationMS = time.Since(started).Milliseconds() }()
	result.Outcome = "ERROR"
	if ctx.Err() != nil {
		result.Code = timeout(ctx, "BUILD_TIMEOUT")
		return
	}
	p, err := r.launch(id)
	if err != nil {
		result.Code = "BUILD_LAUNCH_FAILED"
		return
	}
	defer func() {
		if p.close() != nil {
			result.Outcome, result.Code = "ERROR", "CLEANUP_FAILED"
		}
	}()
	select {
	case <-ctx.Done():
		result.Code = timeout(ctx, "BUILD_TIMEOUT")
	case <-p.done:
		if p.cmd.ProcessState == nil || !p.cmd.ProcessState.Exited() {
			result.Code = "BUILD_INTERRUPTED"
			return
		}
		exit := p.cmd.ProcessState.ExitCode()
		result.ExitCode = &exit
		switch {
		case exit != 0:
			result.Outcome, result.Code = "FAIL", "BUILD_FAILED"
		case p.err != nil:
			result.Code = "BUILD_IO_ERROR"
		default:
			result.Outcome = "PASS"
		}
	}
	return
}

// Start checks whether the target port is free, then waits for a 200 reply on the chosen route.
// An occupied port blocks startup.
func (r *Runner) Start(ctx context.Context, id, route string) (result httpcheck.Result) {
	started := time.Now()
	defer func() { result.DurationMS = time.Since(started).Milliseconds() }()
	result.Outcome, result.Expected = "ERROR", 200
	if ctx.Err() != nil {
		result.Code = timeout(ctx, "START_TIMEOUT")
		return
	}
	host, port := r.address()
	listener, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		result.Outcome, result.Code = "BLOCKED", "TARGET_BUSY"
		return
	}
	if listener.Close() != nil {
		result.Code = "PORT_CLOSE_FAILED"
		return
	}
	p, err := r.launch(id)
	if err != nil {
		result.Code = "START_LAUNCH_FAILED"
		return
	}
	r.app = p
	defer func() {
		if result.Outcome != "PASS" && r.Close() != nil {
			result.Outcome, result.Code = "ERROR", "CLEANUP_FAILED"
		}
	}()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			result.Code = timeout(ctx, "START_TIMEOUT")
			return
		case <-p.done:
			result.Code = "APP_EXITED"
			return
		case <-ticker.C:
			probe, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
			status := httpcheck.Run(probe, r.target, route, 200)
			cancel()
			result.Actual = status.Actual
			if result.Actual/100 == 3 {
				result.Outcome, result.Code = "BLOCKED", "REDIRECT_DENIED"
				return
			}
			if status.Outcome == "PASS" && r.Alive() && ctx.Err() == nil {
				result.Outcome = "PASS"
				return
			}
		}
	}
}
