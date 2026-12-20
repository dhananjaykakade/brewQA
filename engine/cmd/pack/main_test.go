package main

// Packaging tests open a tiny example archive and inspect its contents. This catches mistakes
// before anyone installs a bundle.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestArchive checks file names, bytes and permissions. In particular, an executable must still
// be runnable after extraction.
func TestArchive(t *testing.T) {
	dir := t.TempDir()
	pkg := manifest{
		Name: "@brewqa/linux-x64", Version: version, Private: true,
		OS: []string{"linux"}, CPU: []string{"x64"}, Files: []string{"bin/"},
	}
	binary := entry{"bin/brewqa", 0755, []byte{0, 1, 255}}
	files := []entry{binary, {name: "assertions.mjs"}}
	first, second := filepath.Join(dir, "first.tgz"), filepath.Join(dir, "second.tgz")
	for _, path := range []string{first, second} {
		if err := archive(path, pkg, files[:1]...); err != nil {
			t.Fatal(err)
		}
		if files[1].name != "assertions.mjs" {
			t.Fatal("creating one archive overwrote the files for another")
		}
	}
	if err := archive(first, manifest{}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected overwrite refusal, got %v", err)
	}
	a, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(second); err != nil || !bytes.Equal(a, b) {
		t.Fatalf("identical inputs produced different archives: %v", err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(gz)
	if err := errors.Join(err, gz.Close()); err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for _, want := range []entry{binary, {"package.json", 0644, nil}} {
		h, err := tr.Next()
		if err != nil || h.Typeflag != tar.TypeReg || h.Name != "package/"+want.name || h.Mode != want.mode {
			t.Fatalf("unexpected header for %s: %+v, %v", want.name, h, err)
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		if h.Name == "package/package.json" {
			var compact bytes.Buffer
			expected := `{"name":"@brewqa/linux-x64","version":"` + version + `","private":true,"os":["linux"],"cpu":["x64"],"files":["bin/"]}`
			if err := json.Compact(&compact, body); err != nil || compact.String() != expected {
				t.Fatalf("unexpected manifest: %s, %v", body, err)
			}
		} else if !bytes.Equal(body, want.data) {
			t.Fatal("binary contents changed")
		}
	}
	if h, err := tr.Next(); err != io.EOF {
		t.Fatalf("unexpected archive entry: %+v, %v", h, err)
	}
}

// TestRunRejectsUnsafeOutput tries a relative path and a folder that already exists. Neither
// should receive build output.
func TestRunRejectsUnsafeOutput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", "") // Never invoke the build tool, even if validation regresses.
	if err := run(t.Context(), []string{"--out", "relative"}); err == nil {
		t.Fatal("accepted relative output")
	}
	if err := run(t.Context(), []string{"--out", dir}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing directory refusal, got %v", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("unexpected output: %v, %v", files, err)
	}
}
