# Check a rule you know

Start with one decision the app should make. For a coffee tasting that sells seats in pairs, say this to the person or assistant preparing the test.

> Try four guests. The review should show “4 guests, pickup”. Try three and check that the form flags the gap between allowed group sizes. Two and six are the limits and should both work. Use the practice page only. Stop before booking.

You supply the rule. BrewQA compares the examples you approve. It cannot infer a discount policy or decide which customers qualify for an offer.

## Review the four cases

| Case           | Try | Expected                                                                      | What counts as a pass                   |
| -------------- | --- | ----------------------------------------------------------------------------- | --------------------------------------- |
| Valid          | 4   | The field accepts the number and the review shows the count and pickup choice | Both checks match                       |
| Invalid        | 3   | The number falls between the allowed choices                                  | The browser flags that specific problem |
| Lower boundary | 2   | The minimum is included                                                       | No field error                          |
| Upper boundary | 6   | The maximum is included                                                       | No field error                          |

An invalid example **passes when the expected rejection happens**. If the app refuses three because the maximum is two, the test should fail. That is a different rule.

## Run the practice example

Use a [local development checkout](../../README.md) with Go, Node and Chrome. The [practice page](../../fixtures/browser/tasting.html) uses made-up data. It has no booking service.

1. From the BrewQA root, start the practice page in one terminal.

   ```sh
   node fixtures/browser/serve.mjs clean
   ```

2. In a second terminal at the same root, preview the [plan](../../packages/contracts/examples/americano-rules.v1.6.json). This step reads the file without opening the page.

   ```sh
   go -C engine run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-rules.v1.6.json
   ```

3. Check that all four visits use `/tasting` on `http://127.0.0.1:4173`. Review the examples above, the page audits and the exact steps. If you approve, replace `REVIEWED_SHA256` below with the fingerprint at the end of **your** preview. Each check opens a fresh local browser session. No submit permission is needed.

   ```sh
   go -C engine run ./cmd/brewqa test --root .. --plan packages/contracts/examples/americano-rules.v1.6.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --save
   ```

4. Open the printed `report.html` path or choose its neighboring `summary.json` in the [local viewer](../../apps/web/README.md). Look for four passes. In `odd-group`, **Between allowed values** is the expected and observed result. In `regular-group`, **Text matched** means the displayed count and pickup choice matched the approved text.
5. To repeat only the odd group, replace `RUN_ID` with the saved run ID and supply the same reviewed fingerprint. Stop the practice server with Ctrl+C when finished.

   ```sh
   go -C engine run ./cmd/brewqa retest --root .. --plan packages/contracts/examples/americano-rules.v1.6.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --save --run RUN_ID --only odd-group
   ```

A retest reruns its selected checks and prerequisites. The other three cases keep their original history. Editing a case, answer, expected result or target requires another preview and a new full run.

## Read a surprising result

| Expected           | Observed                     | What to do                                                                                                               |
| ------------------ | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| No field error     | App marked the field invalid | Check that the example really qualifies and the form has finished validating.                                            |
| Above the maximum  | Between allowed values       | Check which limit or increment applies. The field rejected the input for a different reason.                             |
| Text from the plan | Different text               | Compare the displayed amount or message with the last step of your local plan.                                           |
| Any result         | Not checked                  | Read the failed step or blocked prerequisite. A missing field, blocked visit or timeout proves nothing about the answer. |

HTTP 200 only confirms the page opened. A separate page error can fail a visit even when the rule matched. The [runner](../../engine/internal/browser/rules.go) saves short labels for the comparison. Exact text, answers and selectors remain in your local plan. Give tasks neutral names because their IDs appear in reports.

## Write your own examples

Choose a disposable local copy with synthetic data. Tell the reviewer what should happen, the limits, whether the limits count and where the result appears. Ask them to show you each step and its expected answer before approving anything.

- **Get Invoice.** Start with two USD 20 items and no tax. At 10% off, the line should show USD 36.00. At 100% it should show USD 0.00. At 100.01% the discount should trigger the percentage error. Check the starting USD 40.00 before changing the discount so an earlier error cannot explain the result.
- **Evolve AI.** A student name needs two characters. Try Sam, J and Jo. Wait for the empty password error to confirm the app has run validation. J should show a name error. The other names should have none. Leave the password empty and never register an account.

The [project exercises](../../projects/README.md#local-verification-record) use the real components in isolation. They also deliberately expect USD 35.99 and a valid one-letter name. Each mistake must fail for the intended reason.

### For the person preparing a plan

Use [Americano 1.6](../architecture/data-contracts.md#validation-and-business-rules-in-16). Give every audited browser task a `ruleCase` of `valid`, `invalid` or `boundary`. Keep all setup checks. The last step supplies the expectation shown beside the observed result. This fragment checks the odd group.

```json
{
  "ruleCase": "invalid",
  "steps": [
    { "action": "fill", "testId": "guests", "value": "3" },
    { "action": "expectValidity", "testId": "guests", "value": "stepMismatch" }
  ]
}
```

- Use `expectValidity` for a field. Choose a specific [browser validation reason](https://developer.mozilla.org/en-US/docs/Web/API/ValidityState) when it matters. General `invalid` also accepts an app's `aria-invalid="true"`. A valid result means no field error was signaled at that step. For asynchronous validation, check an observable completion signal first.
- Use `expectText` for a displayed message or computed total. Use `expectValue` for an eligible field's exact value. Approval includes the literal. BrewQA does no price calculation of its own.
- Up to four tasks fit in a plan, with one to twelve steps each. An individual plan need not cover all three categories. Split larger sets and review each separately. For changing fields, see [guided visits](form-journeys.md). An approved `submit` needs a separate grant on every run. It rehearses the local handler only.

A pass applies to the examples and pages checked. Server enforcement, stored records, security and release readiness require separate evidence.
