package doctor

import (
	"slices"
	"testing"
)

func TestCapabilityGaps(t *testing.T) {
	missing := inspect(func(string) bool { return false })
	if missing.Browser != "" || missing.Node || !slices.Equal(missing.Warnings, []string{"NODE_MISSING", "BROWSER_MISSING"}) {
		t.Fatalf("missing prerequisites lost: %+v", missing)
	}
	found := inspect(func(name string) bool { return name == "node" || name == "chromium" || name == "pnpm" })
	if found.Browser != "chromium" || !found.Node || !found.PNPM || found.NPM || len(found.Warnings) != 0 {
		t.Fatalf("incorrect capabilities: %+v", found)
	}
}
