// Package discovery identifies one web package. It never evaluates project code.
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
)

const maxManifestBytes = 1 << 20

var (
	ErrManifest = errors.New("MANIFEST_INVALID")
	ErrMissing  = errors.New("MANIFEST_MISSING")
	ErrLimit    = errors.New("DISCOVERY_LIMIT")
	ErrRead     = errors.New("PROJECT_UNREADABLE")
	scriptName  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:-]{0,79}$`)
)

type Project struct {
	Framework string   `json:"framework"`
	Scripts   []string `json:"scripts"`
	Routes    []Route  `json:"candidateRoutes"`
	Gaps      []string `json:"gaps"`
}

type manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Scripts         map[string]string `json:"scripts"`
}

func readManifest(root *os.Root) (manifest, error) {
	var m manifest
	info, err := root.Lstat("package.json")
	if errors.Is(err, fs.ErrNotExist) {
		return m, ErrMissing
	}
	if err != nil || !info.Mode().IsRegular() {
		return m, ErrRead
	}
	if info.Size() > maxManifestBytes {
		return m, ErrLimit
	}
	f, err := root.Open("package.json")
	if err != nil {
		return m, ErrRead
	}
	data, err := io.ReadAll(io.LimitReader(f, maxManifestBytes+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return m, ErrRead
	}
	if len(data) > maxManifestBytes {
		return m, ErrLimit
	}
	var parsed *manifest
	if err := json.Unmarshal(data, &parsed); err != nil || parsed == nil {
		return m, ErrManifest
	}
	return *parsed, nil
}

// Inspect returns names only. Script bodies can contain secrets and are never returned.
func Inspect(ctx context.Context, root *os.Root) (Project, error) {
	p := Project{Scripts: []string{}, Routes: []Route{}, Gaps: []string{}}
	if err := ctx.Err(); err != nil {
		return p, err
	}
	m, err := readManifest(root)
	if err != nil {
		return p, err
	}
	for name := range m.Scripts {
		if scriptName.MatchString(name) {
			p.Scripts = append(p.Scripts, name)
		} else {
			p.gap("SCRIPT_NAME_OMITTED")
		}
	}
	slices.Sort(p.Scripts)
	has := func(pkg string) bool { return m.Dependencies[pkg] != "" || m.DevDependencies[pkg] != "" }
	switch {
	case has("next"):
		p.Framework = "Next.js"
		if has("vite") {
			p.gap("MULTIPLE_FRAMEWORK_HINTS")
		}
		if err := p.nextRoutes(ctx, root); err != nil {
			return Project{}, err
		}
		p.gap("FILESYSTEM_ROUTES_ONLY")
	case has("vite") || has("react"):
		p.Framework = "Vite"
		if has("react") && has("vite") {
			p.Framework = "React + Vite"
		} else if has("react") {
			p.Framework = "React"
		}
		if info, err := root.Lstat("index.html"); err == nil && info.Mode().IsRegular() {
			p.Routes = append(p.Routes, Route{Path: "/", Kind: "page"})
		}
		p.gap("CLIENT_ROUTES_UNKNOWN")
	default:
		p.Framework = "Node.js"
		p.gap("PACKAGE_ONLY")
	}
	if len(p.Routes) == 0 {
		p.gap("NO_ROUTE_CANDIDATES")
	}
	return p, ctx.Err()
}

func (p *Project) gap(gap string) {
	if !slices.Contains(p.Gaps, gap) {
		p.Gaps = append(p.Gaps, gap)
	}
}
