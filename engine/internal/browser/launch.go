// Package browser runs bounded interactions in a new headless Chromium profile.
package browser

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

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

var errMissing = errors.New("BROWSER_MISSING")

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
	defer func() {
		// Chrome's helper processes can briefly retain file handles on Windows.
		deadline := time.Now().Add(time.Second)
		for {
			cleanup := os.RemoveAll(profile)
			if cleanup == nil {
				return
			}
			if time.Now().After(deadline) {
				err = errors.Join(err, cleanup)
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
	}()
	sink, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, sink.Close()) }()

	cmd := exec.CommandContext(ctx, path,
		"--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--disable-background-networking", "--disable-component-update", "--disable-sync", "--disable-breakpad",
		"--disable-dev-shm-usage", "--no-pings", "--window-size=1280,900",
		"--host-resolver-rules=MAP * ~NOTFOUND", "--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
		"--proxy-server=http://"+sink.Addr().String(), "--proxy-bypass-list=<-loopback>",
		"--user-data-dir="+filepath.Join(profile, "data"), "--remote-debugging-pipe")
	cmd.Dir = profile
	cmd.Env = []string{"HOME=" + profile, "TEMP=" + profile, "TMP=" + profile, "TMPDIR=" + profile, "PATH=/usr/bin:/bin"}
	if runtime.GOOS == "windows" {
		cmd.Env = []string{"SYSTEMROOT=" + os.Getenv("SystemRoot"), "USERPROFILE=" + profile, "TEMP=" + profile, "TMP=" + profile, "LOCALAPPDATA=" + profile, "APPDATA=" + profile}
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
		closeErr := send.Close()
		// Limit shutdown even if Chromium stops processing its pipe.
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case waitErr := <-done:
			err = errors.Join(err, closeErr, waitErr)
		case <-time.After(2 * time.Second):
			killErr := cmd.Process.Kill()
			err = errors.Join(err, closeErr, killErr, <-done)
		}
	}()
	if closed != nil {
		return closed
	}
	return use(newClient(ctx, send, receive))
}
