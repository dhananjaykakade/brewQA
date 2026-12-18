package discovery

// Build tiny local projects to check what discovery can promise without starting an app.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fixture creates a temporary package description and the requested files. A test can model an
// empty project by supplying no manifest.
func fixture(t *testing.T, data string, files ...string) *os.Root {
	t.Helper()
	dir := t.TempDir()
	if data != "" {
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range files {
		name := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

// TestNextInventory checks how page folders become route candidates. Conflicting framework
// hints and duplicate routes must remain visible.
func TestNextInventory(t *testing.T) {
	root := fixture(t, `{"dependencies":{"next":"16"},"devDependencies":{"vite":"6"},"scripts":{"dev":"discard this","build:ci":"private command","bad\nname":"ignored"}}`,
		"app/page.tsx", "app/_hidden/page.js", "app/(shop)/products/[id]/page.tsx", "app/health/route.ts",
		"app/@slot/page.jsx", "app/blog/layout.tsx", "app/blog/page.css", "src/app/ignored/page.tsx",
		"src/pages/index.tsx", "src/pages/_document.tsx", "src/pages/api/items/index.ts", "src/pages/types.d.ts",
		"src/pages/help.jsx", "src/pages/.ignored/info.jsx", "node_modules/pages/private.ts")
	p, err := Inspect(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	want := []Route{{Path: "/", Kind: "page"}, {Path: "/api/items", Kind: "api"}, {Path: "/health", Kind: "api"}, {Path: "/help", Kind: "page"}, {Path: "/products/[id]", Kind: "page", Dynamic: true}}
	if p.Framework != "Next.js" || !slices.Equal(p.Scripts, []string{"build:ci", "dev"}) || !slices.Equal(p.Routes, want) {
		t.Fatalf("inventory: %+v", p)
	}
	for _, gap := range []string{"FILESYSTEM_ROUTES_ONLY", "DUPLICATE_ROUTE", "MULTIPLE_FRAMEWORK_HINTS", "SCRIPT_NAME_OMITTED", "ADVANCED_SEGMENT_SKIPPED"} {
		if !slices.Contains(p.Gaps, gap) {
			t.Errorf("missing %s in %v", gap, p.Gaps)
		}
	}
}

// TestFrameworkHints tries small package descriptions for different frameworks. A dependency on
// React alone cannot identify every client route.
func TestFrameworkHints(t *testing.T) {
	for _, tc := range []struct {
		deps, name, gap string
		routes          int
	}{
		{`{"vite":"6","react":"19"}`, "React + Vite", "CLIENT_ROUTES_UNKNOWN", 1},
		{`{"vite":"6"}`, "Vite", "CLIENT_ROUTES_UNKNOWN", 1},
		{`{"react":"19"}`, "React", "CLIENT_ROUTES_UNKNOWN", 1},
		{"{}", "Node.js", "PACKAGE_ONLY", 0},
		{`{"next":"16"}`, "Next.js", "FILESYSTEM_ROUTES_ONLY", 0},
	} {
		root := fixture(t, `{"devDependencies":`+tc.deps+"}", "index.html")
		p, err := Inspect(t.Context(), root)
		if err != nil || p.Framework != tc.name || len(p.Routes) != tc.routes || !slices.Contains(p.Gaps, tc.gap) || (tc.routes == 0) != slices.Contains(p.Gaps, "NO_ROUTE_CANDIDATES") {
			t.Errorf("%s: %+v, %v", tc.name, p, err)
		}
	}
}

// TestManifestAndLimits checks bad descriptions and the inspection budgets. An unreadable or
// oversized input must not produce a confident page list.
func TestManifestAndLimits(t *testing.T) {
	for _, tc := range []struct {
		data string
		want error
	}{
		{"", ErrMissing}, {"null", ErrManifest}, {"[", ErrManifest}, {`{"scripts":{"a":true}}`, ErrManifest},
		{strings.Repeat(" ", maxManifestBytes+1), ErrLimit},
	} {
		if _, err := Inspect(t.Context(), fixture(t, tc.data)); !errors.Is(err, tc.want) {
			t.Errorf("got %v, want %v", err, tc.want)
		}
	}
	if _, err := Inspect(t.Context(), fixture(t, "", "package.json/inside")); !errors.Is(err, ErrRead) {
		t.Errorf("directory as manifest: %v", err)
	}
	root := fixture(t, `{"dependencies":{"next":"16"}}`, "app/a/page.js")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Inspect(ctx, root); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	var p Project
	remaining := 1
	if err := p.scan(t.Context(), root, "app", "app", "", 0, &remaining); !errors.Is(err, ErrLimit) {
		t.Errorf("entry budget: %v", err)
	}
	if err := p.scan(t.Context(), root, "app", "app", "", maxDepth+1, &remaining); !errors.Is(err, ErrLimit) {
		t.Errorf("depth budget: %v", err)
	}
}
