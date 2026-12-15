// Package discovery inventories web packages under an approved root. It never evaluates project code.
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
	Packages  []Member `json:"packages,omitempty"`
	Framework string   `json:"framework"`
	Scripts   []string `json:"scripts"`
	Routes    []Route  `json:"candidateRoutes"`
	Gaps      []string `json:"gaps"`
}

type Member struct {
	Directory string `json:"directory"`
	Project
}

type manifest struct {
	Workspaces      json.RawMessage   `json:"workspaces"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Scripts         map[string]string `json:"scripts"`
}

func readFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrMissing
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrRead
	}
	if info.Size() > limit {
		return nil, ErrLimit
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, ErrRead
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return nil, ErrRead
	}
	if int64(len(data)) > limit {
		return nil, ErrLimit
	}
	return data, nil
}

func readManifest(root *os.Root) (manifest, error) {
	var m manifest
	data, err := readFile(root, "package.json", maxManifestBytes)
	if err != nil {
		return m, err
	}
	var parsed *manifest
	if err := json.Unmarshal(data, &parsed); err != nil || parsed == nil {
		return m, ErrManifest
	}
	return *parsed, nil
}

// Inspect returns names only. Script bodies can contain secrets and are never returned.
func Inspect(ctx context.Context, root *os.Root) (Project, error) {
	remaining := maxEntries
	p, m, err := inspectPackage(ctx, root, &remaining)
	if errors.Is(err, ErrMissing) {
		if info, statErr := root.Lstat("pnpm-workspace.yaml"); statErr == nil && info.Mode().IsRegular() {
			p.Framework = "Workspace"
			err = nil
		}
	}
	if err != nil {
		return Project{}, err
	}
	if err := p.members(ctx, root, m.Workspaces, &remaining); err != nil {
		return Project{}, err
	}
	return p, ctx.Err()
}

func inspectPackage(ctx context.Context, root *os.Root, remaining *int) (Project, manifest, error) {
	p := Project{Scripts: []string{}, Routes: []Route{}, Gaps: []string{}}
	if err := ctx.Err(); err != nil {
		return p, manifest{}, err
	}
	m, err := readManifest(root)
	if err != nil {
		return p, manifest{}, err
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
		if err := p.nextRoutes(ctx, root, remaining); err != nil {
			return Project{}, m, err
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
		if err := p.sourceRoutes(ctx, root, remaining, true); err != nil {
			return Project{}, m, err
		}
		p.gap("CLIENT_ROUTES_UNKNOWN")
	default:
		p.Framework = "Node.js"
		server := has("express") || has("fastify") || has("koa") || has("@koa/router")
		if server || m.Scripts["start"] != "" || m.Scripts["dev"] != "" {
			if err := p.sourceRoutes(ctx, root, remaining, false); err != nil {
				return Project{}, m, err
			}
			if server || len(p.Routes) > 0 {
				p.gap("STATIC_ROUTES_ONLY")
			} else {
				p.gap("PACKAGE_ONLY")
			}
		} else {
			p.gap("PACKAGE_ONLY")
		}
	}
	if len(p.Routes) == 0 {
		p.gap("NO_ROUTE_CANDIDATES")
	}
	slices.Sort(p.Gaps)
	return p, m, ctx.Err()
}

func (p *Project) gap(gap string) {
	if !slices.Contains(p.Gaps, gap) {
		p.Gaps = append(p.Gaps, gap)
	}
}
