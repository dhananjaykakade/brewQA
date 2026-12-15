package discovery

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func addSource(t *testing.T, root *os.Root, name, content string) {
	t.Helper()
	if err := root.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(name, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceCandidates(t *testing.T) {
	for _, manifest := range []string{`{"workspaces":["apps/*"]}`, `{"workspaces":{"packages":["apps/*","apps/api"]}}`, `{}`} {
		root := fixture(t, manifest, "apps/site/index.html", "apps/next/src/app/(group)/blog/[...slug]/page.tsx", "other/app/page.js")
		if manifest == "{}" {
			addSource(t, root, "pnpm-workspace.yaml", "packages:\n  - 'apps/*' # projects\nonlyBuiltDependencies: []\n")
		}
		addSource(t, root, "apps/next/package.json", `{"dependencies":{"next":"16"}}`)
		addSource(t, root, "apps/site/package.json", `{"dependencies":{"react":"19","vite":"7"},"scripts":{"dev":"never-expose"}}`)
		addSource(t, root, "apps/site/src/App.tsx", `// <Route path="/secret" />
  const routes=[{path: '/pricing'}]; const el=<Route path="/account/:id" element={<Account/>} />; /* <Route path="/secret"/> */`)
		addSource(t, root, "apps/site/node_modules/demo/index.js", `const r = {path:'/ignored'}`)
		addSource(t, root, "apps/api/package.json", `{"dependencies":{"express":"5"}}`)
		addSource(t, root, "apps/api/server.js", `app.get('/health', handler); router.post("/users/:id",handler); server.get("/ignored"+key, handler); /* app.get('/ignored', handler) */`)
		addSource(t, root, "other/package.json", `{"dependencies":{"next":"15"}}`)
		p, err := Inspect(t.Context(), root)
		if err != nil || len(p.Packages) != 3 || !slices.Contains(p.Gaps, "SELECT_WORKSPACE_PACKAGE") {
			t.Fatalf("unexpected workspace %v %+v", err, p)
		}
		for i, want := range [][]Route{
			{{"/health", "api", false}, {"/users/:id", "api", true}},
			{{"/blog/[...slug]", "page", true}},
			{{"/", "page", false}, {"/account/:id", "page", true}, {"/pricing", "page", false}},
		} {
			if !slices.Equal(p.Packages[i].Routes, want) {
				t.Fatalf("bad candidates %+v", p.Packages[i])
			}
		}
		data, err := json.Marshal(p)
		if err != nil || strings.Contains(string(data), "never-expose") {
			t.Fatal("leaked script")
		}
	}
}

func TestPnpmOnlyAndNode(t *testing.T) {
	root := fixture(t, "")
	addSource(t, root, "pnpm-workspace.yaml", "packages:\n  - apps/*\n")
	addSource(t, root, "apps/node/package.json", `{"scripts":{"start":"node app.js"}}`)
	addSource(t, root, "apps/node/app.js", `if(req.url==='/status'){res.end('ok')}`)
	p, err := Inspect(t.Context(), root)
	if err != nil || p.Framework != "Workspace" || len(p.Packages) != 1 || !slices.Equal(p.Packages[0].Routes, []Route{{"/status", "api", false}}) {
		t.Fatal(p, err)
	}
}

func TestUnsupportedWorkspaceScope(t *testing.T) {
	for _, pattern := range []string{"../apps/*", "/tmp", "apps/**", "node_modules/*", "apps/../secret", "!apps/private", "apps/*/site"} {
		root := fixture(t, `{"workspaces":["apps/*","`+pattern+`"]}`)
		addSource(t, root, "apps/foo/package.json", "{}")
		p, err := Inspect(t.Context(), root)
		if err != nil || len(p.Packages) != 0 || !slices.Contains(p.Gaps, "WORKSPACE_PATTERN_UNSUPPORTED") {
			t.Errorf("expanded %s: %+v", pattern, p)
		}
	}
	root := fixture(t, `{"dependencies":{"vite":"7"}}`)
	addSource(t, root, "src/app.ts", strings.Repeat(" ", (256<<10)+1))
	if _, err := Inspect(t.Context(), root); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}
