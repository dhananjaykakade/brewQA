// Command pack produces private, local npm tarballs and standalone executables.
// Run it from engine. It never installs packages or contacts a registry.
package main

// A package is a local bundle someone can install. This builder prepares platform files and the
// offline test package in a new folder. Publishing is a separate decision.

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	debug "debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dhananjaykakade/brewQA/engine/internal/buildinfo"
)

// version keeps the launcher, test helper and native programs on the same release number.
const version = buildinfo.Version

// manifest describes an npm package, including its supported machines, installed files and any
// fingerprints for checking binaries.
type manifest struct {
	Name      string            `json:"name"`
	Version   string            `json:"version"`
	Private   bool              `json:"private"`
	OS        []string          `json:"os,omitempty"`
	CPU       []string          `json:"cpu,omitempty"`
	Files     []string          `json:"files"`
	Bin       map[string]string `json:"bin,omitempty"`
	Exports   string            `json:"exports,omitempty"`
	Types     string            `json:"types,omitempty"`
	Engines   map[string]string `json:"engines,omitempty"`
	Optional  map[string]string `json:"optionalDependencies,omitempty"`
	Checksums map[string]string `json:"brewqaChecksums,omitempty"`
}

// entry is one file selected for an archive. Its name, permissions and contents travel
// together.
type entry struct {
	name string
	mode int64
	data []byte
}

// archive writes a package containing just the supplied files and its manifest. For example,
// only the launcher needs to be executable among the JavaScript files.
// Explicit archive entries prevent accidental source inclusion and preserve the
// executable bit even for Linux and macOS packages assembled on Windows.
func archive(file string, pkg manifest, files ...entry) (err error) {
	data, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	defer func() { err = errors.Join(err, tw.Close(), gz.Close(), out.Close()) }()
	for _, item := range append(slices.Clip(files), entry{"package.json", 0644, append(data, '\n')}) {
		header := tar.Header{Name: "package/" + item.name, Mode: item.mode, Size: int64(len(item.data))}
		if err := tw.WriteHeader(&header); err != nil {
			return err
		}
		if _, err := tw.Write(item.data); err != nil {
			return err
		}
	}
	return nil
}

// compile builds BrewQA for a particular operating system and processor and checks those
// details in the finished file.
func compile(ctx context.Context, file, goos, arch string) error {
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-buildvcs=false", "-mod=readonly", "-o", file, "./cmd/brewqa")
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0",
		"GOAMD64=v1", "GOARM64=v8.0", "GOFLAGS=", "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build %s/%s: %w", goos, arch, err)
	}
	info, err := debug.ReadFile(file)
	if err != nil {
		return err
	}
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if info.Path != "github.com/dhananjaykakade/brewQA/engine/cmd/brewqa" ||
		settings["GOOS"] != goos || settings["GOARCH"] != arch || settings["CGO_ENABLED"] != "0" {
		return fmt.Errorf("unexpected executable for %s/%s", goos, arch)
	}
	return nil
}

// assemble packages six platform builds. The offline test bundle includes all six so projects
// can share one dependency across machines.
func assemble(ctx context.Context, dir string) error {
	launcher := manifest{
		Name: "brewqa", Version: version, Private: true,
		Bin:      map[string]string{"brewqa": "./launcher.mjs"},
		Files:    []string{"launcher.mjs", "binary.mjs", "platforms.mjs"},
		Engines:  map[string]string{"node": "^22.13.0 || >=24.0.0"},
		Optional: map[string]string{}, Checksums: map[string]string{},
	}
	var artifacts []string
	var bundled []entry
	for _, osTarget := range []struct{ goos, platform, suffix string }{
		{"linux", "linux", ""}, {"darwin", "darwin", ""}, {"windows", "win32", ".exe"},
	} {
		for _, cpu := range []struct{ goarch, arch string }{{"amd64", "x64"}, {"arm64", "arm64"}} {
			id := osTarget.platform + "-" + cpu.arch
			suffix := osTarget.suffix
			base := filepath.Join(dir, "brewqa-"+id+"-"+version)
			if err := compile(ctx, base+suffix, osTarget.goos, cpu.goarch); err != nil {
				return err
			}
			binary, err := os.ReadFile(base + suffix)
			if err != nil {
				return err
			}
			pkg := manifest{
				Name: "@brewqa/" + id, Version: version, Private: true,
				OS: []string{osTarget.platform}, CPU: []string{cpu.arch}, Files: []string{"bin/"},
			}
			if err := archive(base+".tgz", pkg, entry{"bin/brewqa" + suffix, 0755, binary}); err != nil {
				return err
			}
			launcher.Optional[pkg.Name] = version
			launcher.Checksums[pkg.Name] = fmt.Sprintf("%x", sha256.Sum256(binary))
			bundled = append(bundled, entry{"bin/" + id + suffix, 0755, binary})
			artifacts = append(artifacts, base+suffix, base+".tgz")
		}
	}
	// One offline dev dependency keeps a project's lockfile portable across hosts.
	dev := launcher
	dev.Name = "@brewqa/test"
	dev.Optional = nil
	dev.Exports = "./assertions.mjs"
	dev.Types = "./assertions.d.mts"
	dev.Files = append(slices.Clone(launcher.Files), "assertions.mjs", "assertions.d.mts", "README.md")
	var files []entry
	for _, name := range dev.Files {
		source := name
		if name == "README.md" {
			source = "TESTING.md"
		}
		src, err := os.ReadFile(filepath.Join("..", "packages", "npm", source))
		if err != nil {
			return err
		}
		mode := int64(0644)
		if name == "launcher.mjs" {
			mode = 0755
		}
		files = append(files, entry{name, mode, src})
	}
	file := filepath.Join(dir, "brewqa-"+version+".tgz")
	if err := archive(file, launcher, files[:len(launcher.Files)]...); err != nil {
		return err
	}
	artifacts = append(artifacts, file)
	dev.Files = append(dev.Files, "bin/")
	testFile := filepath.Join(dir, "brewqa-test-"+version+".tgz")
	if err := archive(testFile, dev, append(files, bundled...)...); err != nil {
		return err
	}
	artifacts = append(artifacts, testFile)
	slices.Sort(artifacts)
	var sums strings.Builder
	for _, item := range artifacts {
		content, err := os.ReadFile(item)
		if err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(content), filepath.Base(item))
	}
	return os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums.String()), 0644)
}

// run chooses a fresh output directory. An existing folder is refused so a previous build
// cannot be overwritten.
func run(ctx context.Context, args []string) error {
	var dir string
	switch {
	case len(args) == 0:
		parent, err := filepath.Abs(filepath.Join("..", "packages", "npm", "dist"))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(parent, 0755); err != nil {
			return err
		}
		dir, err = os.MkdirTemp(parent, "brewqa-"+version+"-")
		if err != nil {
			return err
		}
	case len(args) == 2 && args[0] == "--out" && filepath.IsAbs(args[1]):
		dir = args[1]
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
	default:
		return errors.New("usage: pack [--out ABSOLUTE_NEW_DIRECTORY]")
	}
	if err := assemble(ctx, dir); err != nil {
		return fmt.Errorf("incomplete private build in %s: %w", dir, err)
	}
	fmt.Println(dir)
	return nil
}

// main gives packaging a time limit and handles a request to stop it. A failed build returns an
// unsuccessful exit code.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	err := run(ctx, os.Args[1:])
	cancel()
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
