package discovery

// Derive possible Next.js routes from filenames. A file can suggest a page even when the
// running app needs a login or a record number.
// See https://nextjs.org/docs/app

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"
)

// Stop with an explicit gap instead of presenting a truncated inventory as complete.
const (
	maxEntries = 5000
	maxDepth   = 32
)

// Route identifies a possible page or API and whether it needs a value. For example, an order
// page with a variable number needs a concrete example before testing.
type Route struct {
	// Path is a candidate address within the app, such as /help.
	Path string `json:"path"`
	// Kind distinguishes a page for a visitor from a service that returns data.
	Kind string `json:"kind"`
	// Dynamic marks a path that needs a specific value such as a sample order number.
	Dynamic bool `json:"dynamic"`
}

// nextRoutes looks in the supported app and pages locations. A project can place those folders
// directly in the root or under src.
func (p *Project) nextRoutes(ctx context.Context, root *os.Root, remaining *int) error {
	for _, kind := range []string{"app", "pages"} {
		for _, base := range []string{kind, "src/" + kind} {
			info, err := root.Lstat(base)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return ErrRead
			}
			if !info.IsDir() {
				if info.Mode()&fs.ModeSymlink != 0 {
					p.gap("LINK_SKIPPED")
				}
				continue
			}
			if err := p.scan(ctx, root, kind, base, "", 0, remaining); err != nil {
				return err
			}
			break
		}
	}
	p.sortRoutes()
	return nil
}

// sortRoutes puts candidates in a predictable order and removes repeats. A duplicate still
// produces a coverage warning.
func (p *Project) sortRoutes() {
	slices.SortFunc(p.Routes, func(a, b Route) int {
		if a.Path == b.Path {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.Path, b.Path)
	})
	n := len(p.Routes)
	p.Routes = slices.Compact(p.Routes)
	if len(p.Routes) < n {
		p.gap("DUPLICATE_ROUTE")
	}
	slices.Sort(p.Gaps)
}

// scan walks a bounded part of the page tree and skips unsupported structures. A linked
// directory must not expand the approved search.
func (p *Project) scan(ctx context.Context, root *os.Root, router, base, rel string, depth int, remaining *int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth > maxDepth {
		return ErrLimit
	}
	dir, err := root.Open(path.Join(base, rel))
	if err != nil {
		return ErrRead
	}
	items, readErr := dir.ReadDir(*remaining + 1)
	closeErr := dir.Close()
	if (readErr != nil && !errors.Is(readErr, io.EOF)) || closeErr != nil {
		return ErrRead
	}
	*remaining -= len(items)
	if *remaining < 0 {
		return ErrLimit
	}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := item.Name()
		if item.Type()&fs.ModeSymlink != 0 {
			p.gap("LINK_SKIPPED")
			continue
		}
		if strings.HasPrefix(name, ".") || name == "node_modules" || strings.ContainsFunc(name, unicode.IsControl) {
			continue
		}
		if item.IsDir() {
			if router == "app" && strings.HasPrefix(name, "_") {
				continue
			}
			if router == "app" && (strings.HasPrefix(name, "@") || strings.HasPrefix(name, "(.")) {
				p.gap("ADVANCED_SEGMENT_SKIPPED")
				continue
			}
			if err := p.scan(ctx, root, router, base, path.Join(rel, name), depth+1, remaining); err != nil {
				return err
			}
			continue
		}
		if !item.Type().IsRegular() {
			continue
		}
		if route, ok := candidate(router, rel, name); ok {
			p.Routes = append(p.Routes, route)
		}
	}
	return nil
}

// candidate translates a recognized route file into the path a visitor would use. For example,
// app/menu/page.tsx suggests /menu.
func candidate(router, folder, name string) (Route, bool) {
	ext := path.Ext(name)
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx":
	default:
		return Route{}, false
	}
	stem := strings.TrimSuffix(name, ext)
	if strings.HasSuffix(stem, ".d") {
		return Route{}, false
	}
	kind := "page"
	var parts []string
	if router == "app" {
		if stem != "page" && stem != "route" {
			return Route{}, false
		}
		if stem == "route" {
			kind = "api"
		}
		for _, part := range strings.Split(folder, "/") {
			if strings.HasPrefix(part, "(") && strings.HasSuffix(part, ")") {
				continue
			}
			if part != "" {
				parts = append(parts, part)
			}
		}
	} else {
		if folder == "" && (stem == "_app" || stem == "_document" || stem == "_error" || stem == "_middleware") {
			return Route{}, false
		}
		if folder != "" {
			parts = append(parts, folder)
		}
		if stem != "index" {
			parts = append(parts, stem)
		}
		if folder == "api" || strings.HasPrefix(folder, "api/") {
			kind = "api"
		}
	}
	route := "/" + strings.Join(parts, "/")
	return Route{Path: route, Kind: kind, Dynamic: strings.Contains(route, "[")}, true
}
