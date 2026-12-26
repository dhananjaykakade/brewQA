# Did the page actually work?

A server can deliver a page successfully and the app can still refuse an order. In this example both pages return HTTP 200. The shop shows “Decaf with milk” alongside “Milk is unavailable.” A check of the drink name alone would miss the problem.

## Describe the journey in plain language

Tell your developer or local assistant what you would look for. Use invented details. This example needs no login, payment or real order.

> I should see “Customize your coffee” on the menu. Follow that link. I expect “Regular” first, then “Decaf” when I change the blend. Add milk and look for “Decaf with milk”. If the shop shows its order error at any point we check, stop there.

| Step | Action          | What should be visible |
| ---- | --------------- | ---------------------- |
| 1    | Open the menu   | Customize your coffee  |
| 2–3  | Follow the link | Regular                |
| 4–5  | Choose decaf    | Decaf                  |
| 6–7  | Add milk        | Decaf with milk        |

There are seven steps and four text checks. On the broken shop, **3 of 4 confirmed** means the first three results appeared as planned. **Step 7** tells you where to look. Open the original plan to find the exact words. They stay out of the saved report.

## Try the failure and the fix

Start at the BrewQA root with the [local tools](../../README.md) and Chrome available. Use two terminals. Stop any previous practice server on port 4173 before starting this one.

1. In terminal 1, start the shop with milk marked unavailable.

   ```sh
   node fixtures/browser/serve.mjs buggy
   ```

2. In terminal 2, preview the [coffee order](../../packages/contracts/examples/americano-workflow.v1.7.json). This reads the file without visiting the shop.

   ```sh
   go -C engine run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-workflow.v1.7.json
   ```

3. Check the address, the menu and options paths, the steps above and the `order-error` marker. If you approve, replace `REVIEWED_SHA256` with the fingerprint from your preview.

   ```sh
   go -C engine run ./cmd/brewqa test --root .. --plan packages/contracts/examples/americano-workflow.v1.7.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --save
   ```

   Expect `NOT READY`, `SCREEN_ERROR` and exit code 1. Save the run ID. Open `.brewqa/runs/RUN_ID/report.html` directly or select that folder’s `summary.json` in the [local report viewer](../../apps/web/README.md).

4. In terminal 1, stop the shop with Ctrl+C. Start the fixed version on the same port.

   ```sh
   node fixtures/browser/serve.mjs clean
   ```

5. In terminal 2, use the same reviewed fingerprint and replace `RUN_ID` with the failed run’s ID.

   ```sh
   go -C engine run ./cmd/brewqa retest --root .. --plan packages/contracts/examples/americano-workflow.v1.7.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --save --run RUN_ID --only customize
   ```

   Expect **4 of 4 confirmed** and `PASSED CHECKED SCOPE`. The new report links to the original. Stop the shop with Ctrl+C. If you change the plan itself, preview and approve a new full run.

6. In the [viewer](../../apps/web/README.md#compare-a-retest), open the earlier summary, choose **Compare a retest** and select the new one. Check that step 7 failed before the repair and passed afterward. To approve the retest on a private page instead of using step 5, follow the [guided version](project-connection.md#for-the-person-preparing-the-retest).

## Choose markers for your app

Ask a developer to identify one stable element for each result and a distinct error panel. A test ID is a short name on the page. It lets the runner find the right element even if its position changes. For a one-screen check, the developer could start with this markup.

```html
<h1 data-testid="heading">Your order</h1>
<p data-testid="order-error" role="alert" hidden>Milk is unavailable.</p>
```

In a [1.7 browser task](../architecture/data-contracts.md#rendered-workflows-in-17), this fragment checks only the heading and watches the error panel.

```json
{
  "audit": true,
  "errorTestId": "order-error",
  "steps": [{ "action": "expectText", "testId": "heading", "value": "Your order" }]
}
```

For a longer journey, start and end with `expectText`. Add a text check after each important change. Pick an outcome that would differ if the action did nothing, such as a new total. Choose a specific visible label or result instead of a whole page or a value someone typed. Give the same error panel the same ID on each page in the task. Use a separate task if a different error panel matters.

The error panel may be absent or hidden when all is well. Deliberately show it once on a disposable copy to confirm the marker works. A typo in a marker for a normally absent error can otherwise go unnoticed. If an error is the expected behavior, use a [rule example](business-rules.md) or a separate exact text check to confirm that rejection.

## Read the result

| Report                                 | What to do next                                                                                    |
| -------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `SCREEN_ERROR`                         | The chosen error panel appeared. Reproduce the last action locally and read the message there.     |
| `SCREEN_UNSETTLED`                     | The result stayed busy or appeared too briefly. Check the loading indicator and the app’s updates. |
| `ELEMENT_MISSING` or `ELEMENT_HIDDEN`  | Check that the expected screen appeared and that the named element exists and is visible.          |
| `ELEMENT_COVERED`                      | Look for an overlay or another element covering the center of the result.                          |
| `ELEMENT_AMBIGUOUS`                    | Ask the developer to use each marker only once per page.                                           |
| `TEXT_MISMATCH`                        | Compare the result with the exact approved wording, including capitalization.                      |
| All text confirmed but the task failed | Read the other reason. For example, a final page audit can still find a field with no label.       |

## What the check covers

BrewQA samples the named error marker during step inspections. An error takes priority over apparently correct text. Each expected result must have visible dimensions, an unobstructed center and matching rendered text across samples spanning at least 100 ms. A busy result or ancestor delays confirmation. Each step waits up to two seconds within the task deadline. Messages between samples or after the visit, unmarked problems and other screen sizes can escape detection. A passing run covers only the approved steps.

The [local project checks](../../projects/README.md#workflow-checks) exercise Get Invoice’s editor and the Evolve AI exam screens. A confirmation page alone cannot prove the server stored a submission. Keep server actions, security reviews and production readiness separate.

For implementation details see the [workflow contract](../architecture/data-contracts.md#rendered-workflows-in-17), [browser comparisons](../../engine/internal/browser/actions.go) and [browser API references](../engineering/third-party-sources.md#checking-real-projects-by-choice).
