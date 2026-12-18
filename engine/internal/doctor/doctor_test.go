package doctor

// Test missing prerequisites without requiring anyone to uninstall software.

import (
	"slices"
	"testing"
)

// TestCapabilityGaps provides a simulated machine where tools are missing. The user should see
// the missing capabilities in the result.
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
