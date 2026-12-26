package engine_test

// The Go runner and the JavaScript validator share example plans. These tests catch changes to
// what the runner reads, schedules and asks a person to approve.

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/plan"
)

// TestRecordingContract locks the menu and both expected results to one
// fingerprint. Changing the safe sample or a label requires a new approval.
func TestRecordingContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-recording.v1.8.json"
	r, err := plan.Load("..", name)
	if err != nil || r.Hash != "a84ab43addcbb859b07e7e1fb1b3d320e1324b065ccf850ff0dda268b40f6d75" ||
		!slices.Equal(r.Order, []string{"drink"}) || len(r.Plan.Tasks[0].Choices) != 2 {
		t.Fatal("review the recording contract", err, r.Hash)
	}
	data, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, tc := range []struct {
		from, to string
		ok       bool
	}{
		{`"1.8"`, `"1.7"`, false}, {`"click"`, `"submit"`, false},
		{`"select"`, `"follow"`, false}, {`"choices"`, `"Choices"`, false},
		{`"label": "Add milk"`, `"label":"X","label":"Y"`, false},
		{`"Add milk"`, `"change the blend"`, false},
		{`"Add milk"`, `"<unsafe>"`, false},
		{`"milk"`, `"order-error"`, false}, {`"required": true`, `"required": false`, false},
		{`"Regular"`, `" Regular"`, false}, {`"expectText"`, `"expectValue"`, false},
		{`"decaf"`, `"house"`, true}, {`"Add milk"`, `"Extra milk"`, true},
		{`"Decaf with milk"`, `"Decaf only"`, true},
	} {
		mod := bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1)
		if bytes.Equal(mod, data) {
			t.Fatal("stale test", tc)
		}
		if err := os.WriteFile(filepath.Join(dir, "check.json"), mod, 0600); err != nil {
			t.Fatal(err)
		}
		next, err := plan.Load(dir, "check.json")
		if (err == nil) != tc.ok || r.Hash == next.Hash {
			t.Fatal(tc, err)
		}
	}
}

// TestAmericanoBrowserExample loads the greeting plan, checks its three steps and rejects
// unsafe changes to the browser instructions.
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

// TestJourneyContract checks the journey plan fingerprint and rejects invalid edits to its
// interactions.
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

// TestEspressoContractExample confirms that the basic home page example still means a required
// GET expecting 200 within five seconds.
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

// TestEspressoDependenciesExample checks that the home page comes before the deliberate
// missing-page check and that 404 is expected there.
func TestEspressoDependenciesExample(t *testing.T) {
	r, err := plan.Load("..", "packages/contracts/examples/espresso-dependencies.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Order, []string{"home", "missing-page"}) || !slices.Equal(r.Plan.Tasks[1].DependsOn, []string{"home"}) || r.Plan.Tasks[1].Expect.Status != 404 {
		t.Fatalf("unexpected dependency plan: %+v", r)
	}
}

// TestAppContract protects the fingerprint and order of the eight menu tasks, from compiling
// the app through confirming sign-out.
func TestAppContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-app.v1.3.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "758778dcf89d9bce2ec530ab4a7be81abd1a7b90ee3ea7cda4489cd355b19c1a" || !slices.Equal(review.Order, []string{"compile", "serve", "anonymous", "signin", "update", "read", "signout", "signed-out"}) {
		t.Fatal("review app contract and migration notes", review.Hash, err)
	}
}

// TestVisualContract checks that the screenshot example still requests both the page audit and
// the capture.
func TestVisualContract(t *testing.T) {
	review, err := plan.Load("..", "packages/contracts/examples/americano-visual.v1.4.json")
	if err != nil || review.Hash != "1c63c5533126826f26ae52dd3fd9debcca25847e06469d7b64ab4703f6b32fbb" || len(review.Plan.Tasks) != 1 || !review.Plan.Tasks[0].Audit || review.Plan.Tasks[0].Visual.Mode != "capture" {
		t.Fatal("review visual contract and migration notes", review.Hash, err)
	}
}

// TestWorkflowContract pins the approved drink order. Even changing only the
// error marker, for example from order-error to sold-out, needs fresh approval.
func TestWorkflowContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-workflow.v1.7.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "eb648e1133f1cdcaf29830a26142c0d265a7e368025b6e85f9406163c5103240" ||
		!slices.Equal(review.Order, []string{"customize"}) {
		t.Fatal("review workflow contract and migration notes", review.Hash, err)
	}
	raw, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, change := range []struct {
		from, to string
		allowed  bool
	}{
		{`"1.7"`, `"1.5"`, false},
		{`"errorTestId": "order-error",`, "", false},
		{`"order-error"`, `""`, false},
		{`"order-error"`, `"summary"`, false},
		{`"order-error"`, `"milk"`, false},
		{`"order-error"`, `"[role=alert]"`, false},
		{`"order-error"`, `"order-error","errorTestId":"other"`, false},
		{`"errorTestId"`, `"ErrorTestID"`, false},
		{`"audit": true`, `"audit": false`, false},
		{`"audit": true`, `"audit": true,"visual":{"mode":"capture"}`, false},
		{`"audit": true`, `"audit": true,"ruleCase":"valid"`, false},
		{`"expectText"`, `"expectValue"`, false},
		{`"expectText", "testId": "summary", "value": "Decaf with milk"`, `"expectValue", "testId": "summary", "value": "Decaf with milk"`, false},
		{`"Regular"`, `" Regular"`, false},
		{`"order-error"`, `"sold-out"`, true},
		{`"Regular"`, `"Strong"`, true},
	} {
		input := bytes.Replace(raw, []byte(change.from), []byte(change.to), 1)
		if bytes.Equal(input, raw) {
			t.Fatal("stale mutation", change)
		}
		if err := os.WriteFile(filepath.Join(root, "case.json"), input, 0600); err != nil {
			t.Fatal(err)
		}
		updated, err := plan.Load(root, "case.json")
		if (err == nil) != change.allowed || updated.Hash == review.Hash {
			t.Fatal(change, err)
		}
	}
}

// TestRuleContract locks the reviewed sequence and the four outcomes. An edit
// to a case label alone must invalidate the old approval.
func TestRuleContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-rules.v1.6.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "d131dd98bbd96aa651a909c7901ee2c1d52f9396bfcfc25c315096429e7db133" ||
		!slices.Equal(review.Order, []string{"regular-group", "odd-group", "minimum-group", "maximum-group"}) {
		t.Fatal("review rule contract and migration notes", review.Hash, err)
	}
	raw, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, change := range []struct {
		from, to string
		allowed  bool
	}{
		{`"1.6"`, `"1.5"`, false},
		{`"ruleCase": "valid",`, "", false},
		{`"ruleCase": "valid"`, `"ruleCase": "guess"`, false},
		{`"ruleCase": "valid"`, `"ruleCase": ""`, false},
		{`"ruleCase": "valid"`, `"ruleCase":"valid","ruleCase":"invalid"`, false},
		{`"ruleCase": "valid"`, `"ruleCase": "boundary"`, true},
		{`"audit": true`, `"audit": false`, false},
		{`"audit": true`, `"audit": true,"visual":{"mode":"capture"}`, false},
		{`"expectText"`, `"expectRequired"`, false},
		{`"stepMismatch"`, `"valid"`, false},
		{`"stepMismatch"`, `"invalid"`, true},
		{`"4 guests, pickup"`, `"4 tickets"`, true},
	} {
		input := bytes.Replace(raw, []byte(change.from), []byte(change.to), 1)
		if bytes.Equal(input, raw) {
			t.Fatal("stale mutation", change)
		}
		if err := os.WriteFile(filepath.Join(root, "case.json"), input, 0600); err != nil {
			t.Fatal(err)
		}
		updated, err := plan.Load(root, "case.json")
		if (err == nil) != change.allowed || updated.Hash == review.Hash {
			t.Fatal(change, err)
		}
	}
}

// TestFormContract pins both halves of the rehearsal. Removing its audit, changing the
// rule or adding a destination to submit must not quietly reuse this approval.
func TestFormContract(t *testing.T) {
	const name = "packages/contracts/examples/americano-forms.v1.5.json"
	review, err := plan.Load("..", name)
	if err != nil || review.Hash != "ebe2731480f698bbeb1b36884f6f3d567f81488cb50d71a8297d95fa7e6a44d7" ||
		!slices.Equal(review.Order, []string{"delivery", "confirmation"}) {
		t.Fatal("review form contract and migration notes", review.Hash, err)
	}
	raw, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, pair := range [][2]string{
		{`"1.5"`, `"1.4"`}, {`"audit": true`, `"audit": false`}, {`"audit": true`, `"visual":{"mode":"capture"}`},
		{`"valueMissing"`, `"unsupported"`}, {`"true"`, `"yes"`}, {`"action": "submit"`, `"action":"submit","value":"/other"`},
		{`"action": "expectValue"`, `"action":"fill"`}, {`"action": "expectValue"`, `"action":"toggle"`},
	} {
		input := bytes.Replace(raw, []byte(pair[0]), []byte(pair[1]), 1)
		if bytes.Equal(input, raw) {
			t.Fatal("stale mutation", pair)
		}
		if err := os.WriteFile(filepath.Join(root, "bad.json"), input, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := plan.Load(root, "bad.json"); err == nil {
			t.Fatal("accepted", pair)
		}
	}
}
