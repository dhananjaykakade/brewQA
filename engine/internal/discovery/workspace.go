package discovery

// A workspace can hold several apps. Use its declared layout to decide which packages to
// inspect, and report any pattern that is too broad or ambiguous.
// See https://pnpm.io/workspaces

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// maxMembers sets the maximum number of child packages. A larger workspace can be reviewed one
// app at a time.
const maxMembers = 32

// directoryName limits each folder name to a simple segment. A path that reaches into a parent
// folder is outside this format.
var directoryName = regexp.MustCompile(`^[A-Za-z0-9_@][A-Za-z0-9_.@-]{0,99}$`)

// workspacePatterns reads supported package lists from pnpm or package.json. For example,
// apps/* asks for the immediate app folders.
// Accept only the flat, block-list packages key. Never interpret arbitrary YAML,
// follow aliases, expand ** globs or guess which folders an exclusion covers.
func workspacePatterns(root *os.Root, raw json.RawMessage) ([]string, error) {
	data, err := readFile(root, "pnpm-workspace.yaml", 64<<10)
	var patterns []string
	if errors.Is(err, ErrMissing) {
		if raw == nil {
			return nil, nil
		}
		if json.Unmarshal(raw, &patterns) != nil {
			var obj struct {
				Packages []string `json:"packages"`
			}
			if json.Unmarshal(raw, &obj) != nil || obj.Packages == nil {
				return nil, ErrManifest
			}
			patterns = obj.Packages
		}
		return patterns, nil
	}
	if err != nil {
		return nil, err
	}
	inside := false
	for line := range strings.SplitSeq(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		item := strings.TrimSpace(line)
		if item == "" {
			continue
		}
		if !inside {
			if strings.HasPrefix(line, "packages:") {
				if item != "packages:" {
					return nil, ErrManifest
				}
				inside = true
			}
			continue
		}
		if !strings.HasPrefix(item, "- ") {
			if line[0] == ' ' || line[0] == '\t' {
				return nil, ErrManifest
			}
			break
		}
		v := strings.TrimSpace(item[2:])
		if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[0] == v[len(v)-1] {
			v = v[1 : len(v)-1]
		}
		patterns = append(patterns, v)
	}
	return patterns, nil
}

// listEntries charges directory entries against the remaining inspection budget. Opening
// another folder does not reset that budget.
func listEntries(root *os.Root, dir string, remaining *int) ([]os.DirEntry, error) {
	f, err := root.Open(dir)
	if err != nil {
		return nil, ErrRead
	}
	entries, err := f.ReadDir(*remaining + 1)
	if closeErr := f.Close(); closeErr != nil || (err != nil && !errors.Is(err, io.EOF)) {
		return nil, ErrRead
	}
	*remaining -= len(entries)
	if *remaining < 0 {
		return nil, ErrLimit
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

// eligibleDir excludes generated files and installed dependencies. This keeps a copied
// library under node_modules out of the list of projects.
func eligibleDir(name string) bool {
	return directoryName.MatchString(name) && name != "node_modules" && name != "dist" && name != "build" && name != "coverage" && name != "out" && name != "vendor"
}

// members matches declared folders and inspects each supported package. An unsupported wildcard
// produces a visible gap.
func (p *Project) members(ctx context.Context, root *os.Root, raw json.RawMessage, remaining *int) error {
	patterns, err := workspacePatterns(root, raw)
	if errors.Is(err, ErrManifest) {
		p.gap("WORKSPACE_PATTERN_UNSUPPORTED")
		return nil
	}
	if err != nil {
		return err
	}
	if len(patterns) > 64 {
		return ErrLimit
	}
	for _, spec := range patterns {
		parts := strings.Split(spec, "/")
		if len(parts) > 8 {
			return ErrLimit
		}
		for i, v := range parts {
			if !eligibleDir(v) && !(v == "*" && i == len(parts)-1) {
				p.gap("WORKSPACE_PATTERN_UNSUPPORTED")
				return nil
			}
		}
	}
	dirs := map[string]bool{}
	for _, spec := range patterns {
		if err := ctx.Err(); err != nil {
			return err
		}
		base := "."
		for _, v := range strings.Split(spec, "/") {
			if v == "*" {
				entries, err := listEntries(root, base, remaining)
				if err != nil {
					return err
				}
				for _, entry := range entries {
					if entry.Type()&fs.ModeSymlink != 0 {
						p.gap("LINK_SKIPPED")
						continue
					}
					if entry.IsDir() && eligibleDir(entry.Name()) {
						dirs[path.Join(base, entry.Name())] = true
					}
				}
				break
			}
			base = path.Join(base, v)
			info, err := root.Lstat(base)
			if errors.Is(err, fs.ErrNotExist) {
				p.gap("WORKSPACE_DIRECTORY_MISSING")
				break
			}
			if err != nil {
				return ErrRead
			}
			if !info.IsDir() {
				p.gap("WORKSPACE_DIRECTORY_SKIPPED")
				break
			}
			if base == spec {
				dirs[base] = true
			}
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := root.Lstat(path.Join(dir, "package.json")); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if len(p.Packages) >= maxMembers {
			return ErrLimit
		}
		child, err := root.OpenRoot(dir)
		if err != nil {
			return ErrRead
		}
		pkg, _, err := inspectPackage(ctx, child, remaining)
		if closeErr := child.Close(); closeErr != nil {
			return ErrRead
		}
		if errors.Is(err, ErrManifest) || errors.Is(err, ErrRead) || errors.Is(err, ErrMissing) {
			p.gap("WORKSPACE_PACKAGE_UNREADABLE")
			continue
		}
		if err != nil {
			return err
		}
		p.Packages = append(p.Packages, Member{dir, pkg})
	}
	if len(p.Packages) > 1 {
		p.gap("SELECT_WORKSPACE_PACKAGE")
	}
	slices.Sort(p.Gaps)
	return nil
}
