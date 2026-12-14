package engine_test

import (
	"slices"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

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
