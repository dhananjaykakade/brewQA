package security

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const (
	maxFiles   = 16
	maxBytes   = 2 << 20
	totalBytes = 8 << 20
)

// Input is one explicit permission to read a file, for example the bundle
// "public/app.js". A directory never grants permission to discover its files.
type Input struct {
	Kind string
	Path string
}

// Expectations come from the operator. For example, Access "admin" and
// Limit 20 mean an administrator-only operation with 20 calls per window.
// An empty Access keeps the original owner-only comparison.
type Expectations struct {
	Limit  int
	Access string
}

// allowed limits each flag to its documented file types. Hidden folders are
// excluded except for built assets directly under a Next.js static tree.
func (in Input) allowed() bool {
	name := filepath.ToSlash(in.Path)
	if !filepath.IsLocal(in.Path) || !fs.ValidPath(name) || len(name) > 512 || strings.ContainsAny(name, "\\:*?\"<>|\x00\r\n") {
		return false
	}
	parts := strings.Split(name, "/")
	if len(parts) > 32 {
		return false
	}
	for i, p := range parts {
		if p == ".next" && in.Kind == "bundle" && i+2 < len(parts) && parts[i+1] == "static" {
			continue
		}
		if strings.HasPrefix(p, ".") || strings.HasSuffix(p, ".") || strings.TrimSpace(p) != p {
			return false
		}
		switch strings.ToLower(p) {
		case "id_rsa", "id_dsa", "id_ed25519":
			return false
		}
		switch strings.ToLower(path.Ext(p)) {
		case ".key", ".p12", ".pfx", ".pem":
			return false
		}
	}
	ext := strings.ToLower(path.Ext(name))
	switch in.Kind {
	case "source":
		switch ext {
		case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".mts", ".cts", ".vue", ".svelte", ".go", ".py", ".java", ".rb", ".php":
			return true
		}
	case "bundle":
		return ext == ".js" || ext == ".mjs" || ext == ".css" || ext == ".html"
	case "manifest":
		return path.Base(name) == "package.json"
	case "audit", "controls":
		return ext == ".json" && !strings.EqualFold(path.Base(name), "package.json")
	}
	return false
}

// read opens a bounded regular file below the pinned root. For example, a
// symlinked folder cannot substitute another project's bundle for this one.
func read(root *os.Root, name string, remaining int) ([]byte, bool) {
	var info fs.FileInfo
	var err error
	var prefix string
	for part := range strings.SplitSeq(filepath.ToSlash(name), "/") {
		prefix = filepath.Join(prefix, part)
		info, err = root.Lstat(prefix)
		if err != nil || info.Mode()&fs.ModeSymlink != 0 {
			return nil, false
		}
	}
	limit := min(maxBytes, remaining)
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > int64(limit) {
		return nil, false
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, false
	}
	opened, statErr := f.Stat()
	var data []byte
	if statErr == nil && opened.Mode().IsRegular() && os.SameFile(info, opened) {
		data, err = io.ReadAll(io.LimitReader(f, int64(limit)+1))
	}
	closeErr := f.Close()
	return data, err == nil && closeErr == nil && int64(len(data)) == info.Size() &&
		utf8.Valid(data) && !bytes.ContainsRune(data, 0) && len(bytes.TrimSpace(data)) > 0
}

// OpenRoot pins one local workspace for a read-only review. For example, all
// saved runs and browser bundles in a readiness report share that same root.
func OpenRoot(dir string) (*os.Root, error) {
	if strings.TrimSpace(dir) == "" || strings.HasPrefix(filepath.ToSlash(dir), "//") {
		return nil, errors.New("SECURITY_SCOPE_INVALID")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.New("ROOT_UNAVAILABLE")
	}
	return root, nil
}

// Inspect reviews selected files in a new root and closes it before returning.
func Inspect(ctx context.Context, dir string, inputs []Input, expected Expectations) (*Report, error) {
	root, err := OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	r, err := InspectRoot(ctx, root, inputs, expected)
	if closeErr := root.Close(); closeErr != nil {
		return nil, errors.New("ROOT_CLOSE_ERROR")
	}
	return r, err
}

// InspectRoot validates the entire request before reading any file. For example,
// a denied second path rejects the request even when the first path is safe.
// Neither a rate limit nor an access policy can be selected by an evidence file.
func InspectRoot(ctx context.Context, root *os.Root, inputs []Input, expected Expectations) (*Report, error) {
	invalid := errors.New("SECURITY_SCOPE_INVALID")
	if len(inputs) == 0 || len(inputs) > maxFiles {
		return nil, invalid
	}
	selected := map[string]bool{}
	seen := map[string]bool{}
	for _, in := range inputs {
		key := strings.ToLower(filepath.ToSlash(in.Path))
		if !in.allowed() || seen[key] || in.Kind == "controls" && selected[in.Kind] {
			return nil, invalid
		}
		seen[key] = true
		selected[in.Kind] = true
	}
	if expected.Limit < 0 || expected.Limit > 100 || expected != (Expectations{}) && !selected["controls"] {
		return nil, invalid
	}
	if expected.Access != "" && expected.Access != "owner" && expected.Access != "admin" {
		return nil, invalid
	}
	r := &Report{
		Verdict: Checked, FilesRequested: len(inputs), Unchecked: []string{},
		Scope: "Only the selected files were reviewed, numbered in input order. This review cannot establish production readiness.",
	}
	for _, kind := range InputKinds() {
		if !selected[kind] {
			r.Unchecked = append(r.Unchecked, kind)
		}
	}
	remaining := totalBytes
	for i, in := range inputs {
		if ctx.Err() != nil {
			break
		}
		data, ok := read(root, in.Path, remaining)
		remaining -= len(data)
		if !ok {
			r.missing(i+1, in.Kind, "This file could not be reviewed within the read limits.",
				"Choose a readable, nonempty UTF-8 file without links. Allow up to 2 MiB each and 8 MiB overall.")
			continue
		}
		switch in.Kind {
		case "source", "bundle":
			r.exposure(i+1, in.Kind, data)
		case "manifest":
			r.inventory(i+1, data)
		case "audit":
			r.audit(i+1, data)
		case "controls":
			r.controls(i+1, data, expected)
		}
	}
	if ctx.Err() != nil {
		return nil, errors.New("INSPECTION_INTERRUPTED")
	}
	r.summarize(inputs)
	return r, nil
}
