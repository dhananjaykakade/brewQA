// Package browser runs bounded interactions in a new headless Chromium profile.
package browser

// Only the browser opened for this check belongs to BrewQA. A person’s existing browser windows
// and saved logins stay separate.
// See https://chromedevtools.github.io/devtools-protocol/

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// executable finds an approved browser in known installation folders. A local file named chrome
// beside the project is ignored.
// Only fixed system installations are eligible. Never search a project PATH,
// load an executable from a plan, or attach to a user's existing browser.
func executable(name string) string {
	var paths []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if !filepath.IsAbs(base) {
				continue
			}
			switch name {
			case "chrome":
				paths = append(paths, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
			case "edge":
				paths = append(paths, filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"))
			case "chromium":
				paths = append(paths, filepath.Join(base, "Chromium", "Application", "chrome.exe"))
			}
		}
	case "darwin":
		app := map[string]string{"chrome": "Google Chrome", "edge": "Microsoft Edge", "chromium": "Chromium"}[name]
		if app != "" {
			paths = []string{"/Applications/" + app + ".app/Contents/MacOS/" + app}
		}
	case "linux":
		switch name {
		case "chrome":
			paths = []string{"/usr/bin/google-chrome", "/usr/bin/google-chrome-stable", "/opt/google/chrome/chrome"}
		case "chromium":
			paths = []string{"/usr/bin/chromium", "/usr/bin/chromium-browser"}
		case "edge":
			paths = []string{"/usr/bin/microsoft-edge", "/usr/bin/microsoft-edge-stable"}
		}
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

// errMissing indicates that the selected browser could not be found. The page has not been
// tested.
var errMissing = errors.New("BROWSER_MISSING")

// errDebugDenied means the browser refused the private control channel. The user can check
// local browser policy before trying again.
var errDebugDenied = errors.New("BROWSER_DEBUG_DENIED")

// exitWait bounds how long a browser may take to exit after its pipe closes.
const exitWait = 2 * time.Second

// errProfileCleanup names a failed cleanup without disclosing a local path.
var errProfileCleanup = errors.New("BROWSER_PROFILE_CLEANUP")

// removeProfile retries only the disposable folder created for this visit.
// Windows helpers may hold a file after Chrome exits. If Chrome used half a
// second of its two seconds, cleanup can use the remaining second and a half
// in addition to its own second. No page action is repeated.
func removeProfile(profile string, closing time.Time) error {
	deadline := time.Now().Add(time.Second)
	if runtime.GOOS == "windows" && !closing.IsZero() {
		if shared := closing.Add(exitWait + time.Second); shared.After(deadline) {
			deadline = shared
		}
	}
	for {
		err := os.RemoveAll(profile)
		if err == nil {
			return nil
		}
		left := time.Until(deadline)
		if left <= 0 {
			return errors.Join(errProfileCleanup, err)
		}
		time.Sleep(min(25*time.Millisecond, left))
	}
}

// startupCheck watches for a browser that opened but refused test control. A normal warning
// should not cancel a run.
// Chrome can reject the debugging pipe and keep running. Recognize only
// its startup refusals and discard all stderr, including any page content.
type startupCheck struct {
	cancel context.CancelFunc
	denied bool
}

// Write recognizes specific refusal messages during startup. All other browser output is
// discarded to avoid exposing local information.
func (s *startupCheck) Write(chunk []byte) (int, error) {
	if bytes.Contains(chunk, []byte("DevTools remote debugging requires a non-default data directory")) ||
		bytes.Contains(chunk, []byte("DevTools remote debugging is disallowed by the system admin")) {
		s.denied = true
		s.cancel()
	}
	return len(chunk), nil
}

// refuseConnections closes attempted fallback connections without sending anything onward. A
// background browser request should receive an immediate refusal.
// Reject fallback connections immediately. An unopened accept queue can leave
// the browser waiting on a background proxy handshake during startup.
func refuseConnections(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := conn.Close(); err != nil {
			return err
		}
	}
}

// withBrowser creates a temporary profile, connects the test and removes the profile
// afterwards. A cancelled visit must release the same resources as a successful visit.
// The private pipe is also the lifetime signal for the owned browser.
// All application responses are supplied by Go. The fallback proxy is a
// reserved loopback socket with no forwarding service, including for loopback.
func withBrowser(ctx context.Context, name string, use func(*client) error) (err error) {
	path := executable(name)
	if path == "" {
		return errMissing
	}
	profile, err := os.MkdirTemp("", "brewqa-chromium-")
	if err != nil {
		return err
	}
	var closing time.Time
	defer func() { err = errors.Join(err, removeProfile(profile, closing)) }()
	dataDir := filepath.Join(profile, "data")
	if err := os.Mkdir(dataDir, 0700); err != nil {
		return err
	}
	sink, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	stopped := make(chan error, 1)
	go func() { stopped <- refuseConnections(sink) }()
	defer func() {
		closeErr := sink.Close()
		err = errors.Join(err, closeErr, <-stopped)
	}()

	processCtx, stop := context.WithCancel(ctx)
	defer stop()
	startup := &startupCheck{cancel: stop}
	cmd := exec.CommandContext(processCtx, path,
		"--headless", "--enable-automation", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--disable-background-networking", "--disable-component-update", "--disable-sync", "--disable-breakpad",
		"--disable-dev-shm-usage", "--no-pings", "--window-size=1280,900",
		"--host-resolver-rules=MAP * ~NOTFOUND", "--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
		"--proxy-server=http://"+sink.Addr().String(), "--proxy-bypass-list=<-loopback>",
		"--user-data-dir="+dataDir, "--remote-debugging-pipe")
	cmd.Stderr = startup
	cmd.WaitDelay = time.Second
	cmd.Dir = profile
	cmd.Env = []string{"HOME=" + profile, "TEMP=" + profile, "TMP=" + profile, "TMPDIR=" + profile, "PATH=/usr/bin:/bin"}
	if runtime.GOOS == "windows" {
		// Chromium checks that the debug profile is distinct from Windows'
		// default data directory. Both shell folders must exist in our
		// disposable home so Windows can resolve them without the real profile.
		local := filepath.Join(profile, "AppData", "Local")
		roaming := filepath.Join(profile, "AppData", "Roaming")
		for _, folder := range []string{local, roaming} {
			if err := os.MkdirAll(folder, 0700); err != nil {
				return err
			}
		}
		cmd.Env = []string{"SYSTEMROOT=" + os.Getenv("SystemRoot"), "USERPROFILE=" + profile, "TEMP=" + profile, "TMP=" + profile, "LOCALAPPDATA=" + local, "APPDATA=" + roaming}
	}
	input, send, err := os.Pipe()
	if err != nil {
		return err
	}
	receive, output, err := os.Pipe()
	if err != nil {
		return errors.Join(err, input.Close(), send.Close())
	}
	defer func() { err = errors.Join(err, receive.Close()) }()
	if err := configure(cmd, input, output); err != nil {
		return errors.Join(err, input.Close(), output.Close(), send.Close())
	}
	cmd.Args = append(cmd.Args, "about:blank")
	startErr := cmd.Start()
	closed := errors.Join(input.Close(), output.Close())
	if startErr != nil {
		return errors.Join(startErr, closed, send.Close())
	}
	defer func() {
		closing = time.Now()
		closeErr := send.Close()
		// Limit shutdown even if Chromium stops processing its pipe.
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case waitErr := <-done:
			err = errors.Join(err, closeErr, waitErr)
		case <-time.After(exitWait):
			killErr := cmd.Process.Kill()
			err = errors.Join(err, closeErr, killErr, <-done)
		}
		// Wait has joined the single stderr writer.
		if startup.denied {
			err = errors.Join(err, errDebugDenied)
		}
	}()
	if closed != nil {
		return closed
	}
	c := newClient(ctx, send, receive)
	c.browserPID = cmd.Process.Pid
	return use(c)
}
