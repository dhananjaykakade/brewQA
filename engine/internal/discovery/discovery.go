// Package discovery inventories web packages under an approved root. It never evaluates project code.
package discovery

// Discovery is a read-only survey of an approved folder. Finding a page or a script gives the
// reviewer an option to consider, never permission to run it.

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

// maxManifestBytes limits the package description to one mebibyte. An unusually large file
// stops inspection.
const maxManifestBytes = 1 << 20

var (
	// ErrManifest means the project description could not be interpreted.
	ErrManifest = errors.New("MANIFEST_INVALID")
	// ErrMissing means a required project description could not be found.
	ErrMissing = errors.New("MANIFEST_MISSING")
	// ErrLimit stops inspection when the amount of work reaches a fixed boundary.
	ErrLimit = errors.New("DISCOVERY_LIMIT")
	// ErrRead signals a problem reading the selected project.
	ErrRead = errors.New("PROJECT_UNREADABLE")
	// scriptName limits names reported from the scripts list. Commands stay private.
	scriptName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:-]{0,79}$`)
)

// Project summarizes the framework, available script names, possible pages and missing
// coverage. A login route in this list has not been visited.
type Project struct {
	// Packages lists the separate projects found under a shared workspace.
	Packages []Member `json:"packages,omitempty"`
	// Framework is a best guess based on project files, for example Next.js.
	Framework string `json:"framework"`
	// Scripts lists command names such as build without executing them.
	Scripts []string `json:"scripts"`
	// Routes lists possible pages and endpoints that still need to be checked.
	Routes []Route `json:"candidateRoutes"`
	// Gaps explains what the inspection could not determine.
	Gaps []string `json:"gaps"`
}

// Member pairs one application with its location in a larger workspace. Two sites may both have
// a home page at /.
type Member struct {
	Directory string `json:"directory"`
	Project
}

// manifest holds only the parts of package.json needed for discovery. The framework can often
// be identified from its dependencies.
type manifest struct {
	Workspaces      json.RawMessage   `json:"workspaces"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Scripts         map[string]string `json:"scripts"`
}

// readFile reads a bounded regular file under the approved folder. A shortcut to another
// location cannot stand in for that file.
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

// readManifest opens the package description and distinguishes a missing file from one that
// cannot be understood.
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
//
// For example, a workspace with a website and an API can produce two separate lists of
// candidate routes.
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

// inspectPackage chooses a discovery method from the package hints. A Next.js app uses page
// filenames, while a Vite app can declare paths in its source.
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
	// Look for the framework in both regular and development dependencies.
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

// gap records a limitation once. Ten skipped links still need only one warning about links.
func (p *Project) gap(gap string) {
	if !slices.Contains(p.Gaps, gap) {
		p.Gaps = append(p.Gaps, gap)
	}
}
