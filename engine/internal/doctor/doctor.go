// Package doctor checks local prerequisites without launching any program.
package doctor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Capabilities struct {
	OS       string   `json:"os"`
	Arch     string   `json:"arch"`
	Node     bool     `json:"node"`
	NPM      bool     `json:"npm"`
	PNPM     bool     `json:"pnpm"`
	Git      bool     `json:"git"`
	Browser  string   `json:"browser,omitempty"`
	Warnings []string `json:"warnings"`
}

func Check() Capabilities {
	return inspect(func(name string) bool {
		path, err := exec.LookPath(name)
		return err == nil && filepath.IsAbs(path)
	})
}

func inspect(found func(string) bool) Capabilities {
	c := Capabilities{
		OS: runtime.GOOS, Arch: runtime.GOARCH, Node: found("node"),
		NPM: found("npm"), PNPM: found("pnpm"), Git: found("git"), Warnings: []string{},
	}
	if !c.Node {
		c.Warnings = append(c.Warnings, "NODE_MISSING")
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "chrome", "msedge"} {
		if found(name) {
			c.Browser = name
			return c
		}
	}
	for _, candidate := range browserLocations() {
		if found(candidate) {
			c.Browser = filepath.Base(candidate)
			return c
		}
	}
	c.Warnings = append(c.Warnings, "BROWSER_MISSING")
	return c
}

func browserLocations() []string {
	var paths []string
	switch runtime.GOOS {
	case "windows":
		for _, variable := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			dir := os.Getenv(variable)
			if filepath.IsAbs(dir) {
				paths = append(paths, filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe"),
					filepath.Join(dir, "Microsoft", "Edge", "Application", "msedge.exe"))
			}
		}
	case "darwin":
		paths = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
	}
	return paths
}
