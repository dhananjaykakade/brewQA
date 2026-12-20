# Record a visit and try it again

Imagine your customer adds milk **before** choosing decaf. Does that order still work after the next update? Choose the two actions once, read back the order and try the same visit again. When the shop replaces the original milk with oat milk, BrewQA should stop and ask for another review.

A developer first prepares a [menu of allowed actions](../../packages/contracts/examples/americano-recording.v1.8.json). You can choose the order without writing code or entering customer details. This is a guided terminal exercise. BrewQA operates a fresh, headless browser on your computer. Your everyday browser, mouse movements and keyboard history stay outside the recording.

## Try a practice order

Use the [development setup](../../README.md) with Chrome. Open two terminals in the BrewQA folder. Each line below works in PowerShell or a Unix shell. Stop any previous practice shop on port 4173 first.

### 1. Open the shop

In terminal 1, run the following command and leave it running.

```sh
node fixtures/browser/serve.mjs clean
```

In terminal 2, preview the allowed actions. This step only reads the plan.

```sh
go -C engine run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-recording.v1.8.json
```

Check the local address, the `/options` page and both choices. The summary should start at **Regular** and finish at **Decaf with milk**. Stop if the menu contains anything unexpected. The original preview includes the sample values, so keep it private.

### 2. Choose the actions

If you agree with the menu, replace `MENU_SHA256` with the full fingerprint at the end of the preview. A fingerprint identifies the exact instructions you reviewed.

```sh
go -C engine run ./cmd/brewqa record --root .. --plan packages/contracts/examples/americano-recording.v1.8.json --target http://127.0.0.1:4173 --browser chrome --approve MENU_SHA256 --save
```

Enter one number per line. Wait for the next prompt each time.

| Enter | What happens                                                      |
| ----- | ----------------------------------------------------------------- |
| `2`   | Add milk. This choice disappears from the menu.                   |
| `1`   | Change the blend to decaf.                                        |
| `0`   | Check the final drink and the page audit. Save only if both pass. |

Type `q` to discard the visit. A blank line, disconnected input or timeout also ends it without saving a recording. The interactive visit has a three-minute limit, including startup. Each choice is available at most once. Opening a section can make another choice appear.

Keep the **recording ID** printed after success. Nobody placed an order. Stopping early, for example after adding milk alone, misses the final drink and produces no recording.

### 3. Read the recording

Replace `RECORDING_ID` with that 32-character ID. You can do this with the shop stopped.

```sh
go -C engine run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-recording.v1.8.json --recording RECORDING_ID
```

Read the browser, address and steps. Confirm the menu fingerprint matches the original. Step 1 checks the opening drink. Step 2 adds milk, step 3 changes the blend and step 4 checks the final result. The labels come from the reviewed menu. Sample values and text from the page stay out of this review.

### 4. Replay only if the order is right

Use the same recording ID. Replace `REPLAY_SHA256` with the **Replay SHA-256** from step 3. The menu fingerprint and the shorter ID cannot authorize replay.

```sh
go -C engine run ./cmd/brewqa replay --root .. --plan packages/contracts/examples/americano-recording.v1.8.json --target http://127.0.0.1:4173 --browser chrome --recording RECORDING_ID --approve REPLAY_SHA256 --save
```

Look for `PASSED CHECKED SCOPE` and **Visible results confirmed 2 of 2**. The number counts the opening and closing text checks. The report has its own **run ID**. Open `.brewqa/runs/RUN_ID/report.html` locally or select that folder’s `summary.json` in the [report viewer](../../apps/web/README.md). Keep the recording and run IDs separate.

## See what happens when a control changes

Stop terminal 1 with Ctrl+C. Restart the shop on the same address with one label changed.

```sh
node fixtures/browser/serve.mjs changed
```

Repeat the approved replay command in terminal 2. The page still returns HTTP 200 and the checkbox has the same test ID. It now says **Oat milk**. Expect `INCOMPLETE`, `REPLAY_TARGET_CHANGED`, **failed step 2** and **1 of 2** confirmed. BrewQA stops before clicking. Save this blocked run’s ID. The CLI returns exit code 2 for an incomplete run. When using `go run` you may see `exit status 2` and a shell exit code of 1.

If the change was intentional, review what the new choice does, update the menu and record a new visit. If the original label was restored, stop the changed shop and restart `node fixtures/browser/serve.mjs clean`. Substitute the blocked `RUN_ID` and the previous recording ID and replay fingerprint below.

```sh
go -C engine run ./cmd/brewqa retest --root .. --plan packages/contracts/examples/americano-recording.v1.8.json --target http://127.0.0.1:4173 --profile americano --browser chrome --recording RECORDING_ID --approve REPLAY_SHA256 --run RUN_ID --only drink --save
```

The new run should link to the blocked one and confirm both results. Stop the shop with Ctrl+C. To see a different failure, the [buggy shop](rendered-workflows.md) keeps the original checkbox but shows the marked order error. That is a failed app check (`SCREEN_ERROR`).

## If you get stuck

| What you see                      | What to do                                                                                                                                             |
| --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| A choice is missing               | Check whether the control is visible, enabled, uniquely identified and safe. Ask the developer to check its label and type. Never paste a real answer. |
| `RECORDING_INVALID`               | Use the original project folder and recording ID. A missing or edited recording needs a fresh visit.                                                   |
| `RECORDING_PLAN_MISMATCH`         | The reviewed menu has changed. Review the new expectations and record again.                                                                           |
| `APPROVAL_MISMATCH`               | Check the address. Use the menu fingerprint to record and the replay fingerprint to replay.                                                            |
| `TEXT_MISMATCH` or `SCREEN_ERROR` | Check the visible result and any marked error. Keep the original expectation while investigating.                                                      |

## Preparing a menu for your own app

Ask the owner to name one local page, its allowed assets, an error message to watch for and two visible results. For example, “Start at Add line item. Let me enter the sample price and quantity in either order. After the discount I expect USD 36.00.” Use invented sample values and short, non-sensitive action labels. Give each intended control a stable `data-testid`. Only use trusted, disposable pages with reviewed event handlers.

A [version 1.8 menu](../architecture/data-contracts.md#recording-menus-in-18) supports one to ten choices. You can fill a safe text field, select a single option, click a checkbox, radio or explicit `type="button"`, or toggle a native details section. It excludes form submission, navigation, screenshots, file selection and sensitive controls. Actions use browser events on the verified element. Apps that require physical pointer events, keystroke timing or trusted user gestures need a separate test.

The recording under `.brewqa/recordings/RECORDING_ID/recording.json` contains a format number, random identifier, browser name, menu fingerprint, choice numbers and control fingerprints. It omits sample answers, element names, page text, URLs and screenshots. Keep the menu, recordings and reports private. A fingerprint can detect differences in the checked attributes. It cannot prove that the code behind an unchanged button still behaves the same way. Always check the final result.

Recording and replay run in the local CLI. The website explains the steps and reads reports locally. A passing replay covers only that visit. It cannot establish production readiness, payment handling, account creation or database persistence. See the [Get Invoice and Evolve AI exercises](../../projects/README.md#recording-checks) and [implementation sources](../engineering/third-party-sources.md#checking-real-projects-by-choice).
