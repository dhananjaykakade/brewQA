package engine_test

import (
	"encoding/json"
	"os"
	"testing"
)

// A shared example must remain readable by Go without coercing deadlines, statuses or flags.
// These test-only types deliberately do not provide a runner or a runtime validator.
func TestEspressoContractExample(t *testing.T) {
	file, err := os.Open("../packages/contracts/examples/espresso-http.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()

	var plan struct {
		SchemaVersion string
		PlanID        string
		Target        string
		Profile       string
		Tasks         []struct {
			ID        string
			Kind      string
			Method    string
			Path      string
			Expect    struct{ Status int }
			TimeoutMs int
			DependsOn []string
			Required  bool
		}
	}
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&plan); err != nil {
		t.Fatal(err)
	}
	if plan.SchemaVersion != "1.0" || plan.Profile != "espresso" || plan.PlanID != "checkout-smoke" ||
		plan.Target != "http://localhost:3000" || len(plan.Tasks) != 1 {
		t.Fatal("unexpected example metadata or task count")
	}
	task := plan.Tasks[0]
	if task.ID != "home-200" || task.Kind != "http" || task.Method != "GET" || task.Path != "/" ||
		task.Expect.Status != 200 || task.TimeoutMs != 5000 || !task.Required ||
		task.DependsOn == nil || len(task.DependsOn) != 0 {
		t.Fatal("shared example no longer represents the expected required GET assertion")
	}
}
