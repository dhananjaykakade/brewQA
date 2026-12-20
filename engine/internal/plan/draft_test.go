package plan

// The test project has a known set of pages. These examples distinguish safe suggestions from
// changes that require fresh review.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// TestProposals checks the proposal format and rejects made-up routes, unknown packages and
// public targets.
func TestProposals(t *testing.T) {
	for _, raw := range []string{
		`[{"path":"/","path":"/","status":200}]`,
		`[{"Path":"/","status":200}]`,
		`[{"path":"/","status":200,"method":"DELETE"}]`,
		`[{"path":"/","status":200,"session":"admin"}]`,
		`[{"path":"/","status":200,"steps":[{"action":"fill","testId":"x","value":null}]}]`,
		`[{"path":"/","status":200,"capture":false}]`,
		`[{"path":"/","status":200,"command":{}}]`,
		`[]`, `null`,
	} {
		if _, ok := Proposals([]byte(raw)); ok {
			t.Fatal(raw)
		}
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Fatal(err)
		}
	}()
	if err := root.WriteFile("package.json", []byte(`{"dependencies":{"vite":"1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("index.html", []byte("private-input"), 0600); err != nil {
		t.Fatal(err)
	}
	checks, ok := Proposals([]byte(`[{"path":"/","status":200,"audit":true,"capture":true,"steps":[{"action":"expectText","testId":"hello","value":"Hi"}]}]`))
	if !ok {
		t.Fatal("rejected proposed assertion")
	}
	opts := DraftOptions{Target: "http://127.0.0.1:4030", Checks: checks}
	draft, err := Draft(t.Context(), root, opts)
	if err != nil || *draft.Plan.Tasks[0].Steps[0].Value != "Hi" || !draft.Plan.Tasks[0].Audit || draft.Plan.Tasks[0].Visual == nil {
		t.Fatal(draft, err)
	}
	opts.Package = "../other"
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("accepted unknown package")
	}
	opts.Package = ""
	opts.Checks[0].Path = "/unknown"
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("invented route")
	}
	opts.Checks[0].Path = "/"
	// A proposed requirement belongs in a form visit. A host cannot add the audit itself.
	form, ok := Proposals([]byte(`[{"path":"/","status":200,"steps":[{"action":"expectRequired","testId":"email","value":"true"}]}]`))
	if !ok {
		t.Fatal("invalid form proposal")
	}
	opts.Checks = form
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("missing audit accepted")
	}
	opts.Checks[0].Audit = true
	if draft, err := Draft(t.Context(), root, opts); err != nil || draft.Plan.SchemaVersion != "1.5" || !draft.Plan.Tasks[0].Audit {
		t.Fatal("wrong form proposal", err)
	}
	rules, ok := Proposals([]byte(`[{"path":"/","status":200,"audit":true,"ruleCase":"boundary","steps":[{"action":"expectText","testId":"total","value":"USD 0.00"}]},
	{"path":"/","status":200,"audit":true,"ruleCase":"invalid","steps":[{"action":"expectValidity","testId":"discount","value":"invalid"}]}]`))
	if !ok {
		t.Fatal("rejected rule proposal")
	}
	opts.Checks = rules
	if draft, err := Draft(t.Context(), root, opts); err != nil || draft.Plan.SchemaVersion != "1.6" || draft.Plan.Tasks[0].RuleCase != "boundary" {
		t.Fatal("lost case or changed version", err)
	}
	opts.Checks[1].RuleCase = ""
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("unlabelled task accepted")
	}
	// A browser action such as toggle must not downgrade a workflow to a form.
	workflow, ok := Proposals([]byte(`[{"path":"/","status":200,"audit":true,"errorTestId":"unavailable","steps":[{"action":"expectText","testId":"title","value":"Menu"},{"action":"toggle","testId":"extras"},{"action":"expectText","testId":"details","value":"Coffee"}]}]`))
	if !ok {
		t.Fatal("rejected workflow proposal")
	}
	opts.Checks = append(workflow, workflow[0])
	if draft, err := Draft(t.Context(), root, opts); err != nil || draft.Plan.SchemaVersion != "1.7" || draft.Plan.Tasks[0].ErrorTestID != "unavailable" {
		t.Fatal("lost the error marker", err)
	}
	opts.Checks[1].ErrorTestID = ""
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("mixed workflow and unguarded visit")
	}
	opts.Checks = form
	opts.Target = "http://example.invalid:1234"
	if _, err := Draft(t.Context(), root, opts); err == nil {
		t.Fatal("public target accepted")
	}
}

// TestVisualScope proves that only supported plan versions can request images. Changing the
// pixel allowance from one to two must change the approval fingerprint.
func TestVisualScope(t *testing.T) {
	raw, err := os.ReadFile("../../../packages/contracts/examples/americano-visual.v1.4.json")
	if err != nil {
		t.Fatal(err)
	}
	review, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"1.4", "1.3"}, {`"capture"`, `"compare"`}, {`"capture"`, `"export"`}, {`"audit": true`, `"audit": false`}, {`"mode": "capture"`, `"mode": "capture","maxChangedPixels":0`},
	} {
		invalid := strings.Replace(string(raw), change[0], change[1], 1)
		if _, err := parse([]byte(invalid)); err == nil {
			t.Fatal(change)
		}
	}
	p := review.Plan
	tolerance := 1
	p.Tasks[0].Visual = &visual.Spec{Mode: "compare", SHA256: strings.Repeat("a", 64), BaselineRun: strings.Repeat("b", 32), MaxChangedPixels: &tolerance}
	for _, n := range []int{1, 2} {
		tolerance = n
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		changed, err := parse(data)
		if err != nil || changed.Hash == review.Hash {
			t.Fatal(changed.Hash, err)
		}
		review = changed
	}
}
