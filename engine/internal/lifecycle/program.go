// Package lifecycle runs only reviewed local Node entry points. A plan
// cannot choose an executable or supply source code, environment or flags.
package lifecycle

// A reviewed command includes a fingerprint of its exact file contents. Editing even a comment
// changes that fingerprint and requires a fresh review.
// See https://nodejs.org/api/

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// maxScript limits each entry script to 256 KiB. Larger files cannot be approved for startup
// this way.
const maxScript = 256 << 10

// Command names a local module, its expected SHA-256 fingerprint and its arguments. An empty
// argument list is explicit.
type Command struct {
	// Entry names one reviewed .mjs file inside the approved folder.
	Entry string `json:"entry"`
	// SHA256 identifies the exact script bytes, including spaces and comments.
	SHA256 string `json:"sha256"`
	// Args passes each argument separately. Use an empty list if none are needed.
	Args []string `json:"args"`
}

var (
	// slug checks one folder or file name at a time.
	slug = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}$`)
	// arg limits the characters and length of each program argument.
	arg = regexp.MustCompile(`^[A-Za-z0-9_.:/=@+-]{1,128}$`)
	// digest recognizes a SHA-256 fingerprint written in lowercase hexadecimal.
	digest = regexp.MustCompile(`^[a-f0-9]{64}$`)
	// errScript identifies a command that could not pass the file or scope checks.
	errScript = errors.New("COMMAND_DENIED")
)

// Valid checks a command's shape. For example, an absolute path or an argument containing ".."
// is rejected.
func (c Command) Valid() bool {
	if !digest.MatchString(c.SHA256) || !fs.ValidPath(c.Entry) || !filepath.IsLocal(c.Entry) || path.Ext(c.Entry) != ".mjs" || len(c.Entry) > 512 || c.Args == nil || len(c.Args) > 16 {
		return false
	}
	for _, part := range strings.Split(c.Entry, "/") {
		if !slug.MatchString(part) || part == "node_modules" {
			return false
		}
	}
	for _, a := range c.Args {
		if !arg.MatchString(a) || strings.Contains(a, "..") || strings.HasPrefix(a, "/") || strings.Contains(a, ":") {
			return false
		}
	}
	return true
}

// script holds the reviewed bytes and the directory they came from so the launch can check the
// directory again.
type script struct {
	source []byte
	dir    string
	info   os.FileInfo
	args   []string
}

// snapshot reads the file under the approved root and verifies its fingerprint. A changed entry
// gives COMMAND_DIGEST_MISMATCH.
// Pin the reviewed bytes before the first effect. The script runs on stdin
// from its own directory so a later file change cannot replace the entry.
func snapshot(root *os.Root, c Command) (script, error) {
	if !c.Valid() {
		return script{}, errScript
	}
	name := "."
	for _, part := range strings.Split(c.Entry, "/") {
		name = path.Join(name, part)
		info, err := root.Lstat(name)
		if err != nil || info.Mode()&fs.ModeSymlink != 0 {
			return script{}, errScript
		}
		if name == c.Entry && (!info.Mode().IsRegular() || info.Size() > maxScript) {
			return script{}, errScript
		}
	}
	f, err := root.Open(c.Entry)
	if err != nil {
		return script{}, errScript
	}
	data, readErr := io.ReadAll(io.LimitReader(f, maxScript+1))
	if closeErr := f.Close(); readErr != nil || closeErr != nil || len(data) == 0 || len(data) > maxScript {
		return script{}, errScript
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != c.SHA256 {
		return script{}, errors.New("COMMAND_DIGEST_MISMATCH")
	}
	folder := path.Dir(c.Entry)
	info, err := root.Stat(folder)
	if err != nil || !info.IsDir() {
		return script{}, errScript
	}
	dir, err := filepath.Abs(filepath.Join(root.Name(), filepath.FromSlash(folder)))
	if err != nil {
		return script{}, errScript
	}
	return script{source: data, info: info, dir: dir, args: c.Args}, nil
}

// Check checks that the chosen file still matches the plan without starting it.
func Check(root *os.Root, c Command) error {
	_, err := snapshot(root, c)
	return err
}

// Runner keeps the trusted Node executable, approved scripts and any running app together for
// one suite.
type Runner struct {
	node, target string
	scripts      map[string]script
	app          *process
}

// Prepare checks every entry before starting work. A valid build paired with a changed server
// script cannot start a partial run.
func Prepare(root *os.Root, target, node string, commands map[string]Command) (*Runner, error) {
	r := &Runner{target: target, scripts: make(map[string]script)}
	if len(commands) == 0 {
		return r, nil
	}
	if !httpcheck.Allowed(target, "/") || !filepath.IsAbs(node) {
		return nil, errScript
	}
	// The operator selects the trusted executable, never the plan. Stat the
	// exact file without requiring directory listing rights on every ancestor.
	executable := filepath.Clean(node)
	base := strings.ToLower(filepath.Base(executable))
	info, err := os.Stat(executable)
	if err != nil || !info.Mode().IsRegular() || (base != "node" && base != "node.exe") {
		return nil, errScript
	}
	r.node = executable
	for id, c := range commands {
		src, err := snapshot(root, c)
		if err != nil {
			return nil, err
		}
		r.scripts[id] = src
	}
	return r, nil
}
