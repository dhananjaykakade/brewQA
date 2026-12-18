package plan

// Start with the shared sample app plan and change one rule at a time. This makes each rejected
// version easy to explain.

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
)

// TestAppScope tries cases such as signing in before startup and using a session after logout.
// It also checks that changing approved inputs changes the fingerprint.
func TestAppScope(t *testing.T) {
	raw, err := os.ReadFile("../../../packages/contracts/examples/americano-app.v1.3.json")
	if err != nil {
		t.Fatal(err)
	}
	original, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func([]Task){
		"start without build": func(ts []Task) { ts[1].DependsOn = []string{} },
		"login without app":   func(ts []Task) { ts[3].DependsOn = []string{} },
		"implicit login":      func(ts []Task) { ts[4].DependsOn = []string{"serve"} },
		"wrong session":       func(ts []Task) { ts[4].Session = "serve" },
		"retired session":     func(ts []Task) { ts[7].Session = "signin" },
		"two logins":          func(ts []Task) { ts[7] = ts[3]; ts[7].ID = "duplicate" },
		"two builds":          func(ts []Task) { ts[7] = ts[0]; ts[7].ID = "duplicate" },
		"inline login":        func(ts []Task) { ts[3].Body = ts[4].Body },
		"secret":              func(ts []Task) { ts[4].Body[0].Name = "password" },
		"secret header":       func(ts []Task) { ts[4].Expect.Headers[0].Name = "Set-Cookie" },
		"secret path":         func(ts []Task) { ts[4].Expect.JSON[0].Pointer = "/secret" },
		"redirect":            func(ts []Task) { ts[2].Expect.Status = 301 },
		"traversal":           func(ts []Task) { ts[1].Path = "/../redirect" },
		"foreign url":         func(ts []Task) { ts[3].Path = "https://other.invalid" },
		"GET with body":       func(ts []Task) { ts[4].Method = "GET" },
		"ambiguous body":      func(ts []Task) { ts[4].Body = append(ts[4].Body, ts[4].Body[0]) },
		"non-scalar":          func(ts []Task) { ts[4].Body[0].Value = json.RawMessage("{}") },
		"excess budget":       func(ts []Task) { ts[0].TimeoutMS = 120001 },
		"nonzero build":       func(ts []Task) { *ts[0].Expect.ExitCode = 1 },
		"foreign entry":       func(ts []Task) { ts[0].Command.Entry = "../script.mjs" },
		"api command":         func(ts []Task) { ts[2].Command = ts[0].Command },
		"discarded assertion": func(ts []Task) { ts[1].Expect.Headers = []httpcheck.Header{{Name: "X-Mode", Value: "test"}} },
	} {
		t.Run(name, func(t *testing.T) {
			var p Document
			if err := json.Unmarshal(raw, &p); err != nil {
				t.Fatal(err)
			}
			mutate(p.Tasks)
			input, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parse(input); err == nil {
				t.Fatal("accepted invalid scope")
			}
		})
	}
	for _, mutate := range []func([]Task){
		func(ts []Task) { ts[0].Command.Args = []string{"different"} },
		func(ts []Task) { ts[4].Body[0].Value = json.RawMessage(`"other"`) },
		func(ts []Task) { ts[4].Expect.JSON[0].Equals = json.RawMessage("1") },
		func(ts []Task) { ts[4].Expect.Headers[0].Value = "different" },
		func(ts []Task) { ts[3].Cookie = "another" },
	} {
		p, err := parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		mutate(p.Plan.Tasks)
		changed, err := json.Marshal(p.Plan)
		if err != nil {
			t.Fatal(err)
		}
		reviewed, err := parse(changed)
		if err != nil || reviewed.Hash == original.Hash {
			t.Fatal("input missing from digest", err)
		}
	}
}
