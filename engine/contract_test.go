package engine_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

func TestAmericanoBrowserExample(t *testing.T) {
	const name = "packages/contracts/examples/americano-browser.v1.1.json"
	r, err := plan.Load("..", name)
	if err != nil {
		t.Fatal(err)
	}
	if r.Hash != "ba976ec7d1acb8eb59c2b64f5b643471d847dc168f15f8935fd6b48660748fc7" || r.Plan.Profile != "americano" || len(r.Plan.Tasks) != 1 || len(r.Plan.Tasks[0].Steps) != 3 {
		t.Fatalf("review the browser contract and migration notes: %s", r.Hash)
	}
	raw, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, pair := range [][2]string{
		{`"1.1"`, `"1.0"`}, {`"americano"`, `"espresso"`}, {`"expectText"`, `"fill"`},
		{`"fill"`, `"eval"`}, {`"testId"`, `"TestId"`}, {`"Sam"`, `"Sam","value":"changed"`},
		{`"/greeting.js"`, `"//other.invalid/script"`}, {`"browser"`, `"http"`},
	} {
		invalid := bytes.Replace(raw, []byte(pair[0]), []byte(pair[1]), 1)
		if err := os.WriteFile(filepath.Join(dir, "invalid.json"), invalid, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := plan.Load(dir, "invalid.json"); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestJourneyContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-journey.v1.2.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "6dfc25423ff8a93df369bede62ebbd1c0f64c44e127d21430ddb03b85efb6892" {
		t.Fatal(review.Hash, err)
	}
	data, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, pair := range [][2]string{{"1.2", "1.1"}, {"/options", "/../other"}, {"/options", "/menu"}, {"/options", "//other.invalid"}, {"expectText", "select"}, {`"true"`, `"yes"`}, {"expectVisible", "follow"}} {
		mutated := bytes.Replace(data, []byte(pair[0]), []byte(pair[1]), 1)
		if err := os.WriteFile(filepath.Join(dir, "invalid.json"), mutated, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := plan.Load(dir, "invalid.json"); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestEspressoContractExample(t *testing.T) {
	review, err := plan.Load("..", "packages/contracts/examples/espresso-http.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	p := review.Plan
	if p.SchemaVersion != "1.0" || p.Profile != "espresso" || p.ID != "checkout-smoke" || p.Target != "http://localhost:3000" || len(p.Tasks) != 1 {
		t.Fatal("unexpected example metadata or task count")
	}
	task := p.Tasks[0]
	if task.ID != "home-200" || task.Kind != "http" || task.Method != "GET" || task.Path != "/" || task.Expect.Status != 200 || task.TimeoutMS != 5000 || !*task.Required || task.DependsOn == nil || len(task.DependsOn) != 0 {
		t.Fatal("unexpected shared assertion")
	}
	if review.Hash != "05de31fdc117b91a1d935740a26841e6d3879c04c7a2ebda0e2163b9b68e050c" {
		t.Fatal("the v1 review hash changed; check the migration notes")
	}
}

func TestEspressoDependenciesExample(t *testing.T) {
	r, err := plan.Load("..", "packages/contracts/examples/espresso-dependencies.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Order, []string{"home", "missing-page"}) || !slices.Equal(r.Plan.Tasks[1].DependsOn, []string{"home"}) || r.Plan.Tasks[1].Expect.Status != 404 {
		t.Fatalf("unexpected dependency plan: %+v", r)
	}
}

func TestAppContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-app.v1.3.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "a02be7ae76956df0438ea5ad83152fbb6da092ec52521f87f98496689b25546a" || !slices.Equal(review.Order, []string{"compile", "serve", "anonymous", "signin", "update", "read", "signout", "signed-out"}) {
		t.Fatal("review app contract and migration notes", review.Hash, err)
	}
}

func TestVisualContract(t *testing.T) {
	review, err := plan.Load("..", "packages/contracts/examples/americano-visual.v1.4.json")
	if err != nil || review.Hash != "1c63c5533126826f26ae52dd3fd9debcca25847e06469d7b64ab4703f6b32fbb" || len(review.Plan.Tasks) != 1 || !review.Plan.Tasks[0].Audit || review.Plan.Tasks[0].Visual.Mode != "capture" {
		t.Fatal("review visual contract and migration notes", review.Hash, err)
	}
}
