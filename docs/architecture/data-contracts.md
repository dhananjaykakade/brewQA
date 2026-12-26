# Data contracts

The [draft plan source](../../packages/contracts/src/plan.ts) produces a TypeScript type and draft-07 JSON Schema for the [Espresso example](../../packages/contracts/examples/espresso-http.v1.json). Build with `pnpm --filter @brewqa/contracts build`. The schema file is emitted under `packages/contracts/dist/`. Tests exercise the TypeScript validator, JSON Schema and a Go decoder.

The subset accepts schema version 1.0, a separate HTTP or HTTPS origin without embedded user information, the espresso profile and one or more GET tasks with IDs, paths, expected status, deadline, dependencies and a required flag. The example uses the exact values on page 8. The [second fixture](../../packages/contracts/examples/espresso-dependencies.v1.json) adds a dependent 404 assertion. Structural validation does not establish target safety, dependency correctness or permission.

## CLI constraints for version 1.0

The two shared fixtures must pass Zod, the generated JSON Schema and the Go reader. The CLI adds execution limits. It accepts one regular UTF-8 JSON file up to 64 KiB under the selected root, with exact key spelling, no duplicate or unknown fields, no nulls and no trailing document. Use integers in decimal notation without fractions or exponents. Plan and task IDs contain 1 to 64 ASCII letters, digits, dots, underscores or hyphens, beginning with a letter or digit.

The runner allows 1 to 16 HTTP GET tasks on one explicitly approved loopback origin. See the [HTTP policy](../../engine/README.md#check-one-http-status). Each task requires a status from 200 to 599, a deadline from 1 to 5,000 ms, an explicit boolean `required` and an array of unique prerequisites. IDs must be unique. Cycles, self-dependencies and missing prerequisites are rejected. The earliest ready task in file order runs first. A schema-valid plan for other hosts or protocols remains ineligible.

## Hash and migration notes

The v1 preview hash is lowercase SHA-256 over compact UTF-8 JSON emitted by Go for the validated `Document`. Fields use the order shown in the original example. JSON object order and insignificant whitespace do not matter. Array order and all field values matter. The shared example digest is pinned in the [Go compatibility test](../../engine/contract_test.go).

This change adds execution policy without changing the 1.0 wire format. The hash pins the plan, excluding the local file location and app state. Re-review after changing any assertion, dependency, timeout, origin or task order. Reject unsupported versions. Add explicit migration tests and fresh approval before changing normalization or accepting a new wire version.

## Americano 1.1

Use the [browser example](../../packages/contracts/examples/americano-browser.v1.1.json) for an interaction plan. Keep existing Espresso files at version 1.0. Their normalized hashes and validation remain unchanged. Browser steps in 1.0 and mixed profiles are rejected. Review the new hash after changing any literal, assertion, dependency, step order or asset. An existing HTTP record cannot authorize a browser run.

- Set `schemaVersion` to `1.1`, `profile` to `americano`, and specify one to four `browser` tasks. Each requires GET, one approved loopback path, status 200, an explicit required flag, dependencies and a timeout of 1 to 15,000 ms. The run budget is 30 seconds. Tasks execute serially.
- Use one to twelve ordered steps. Each takes an `action` and a `testId` matching the task ID syntax. Only `fill` and `expectText` take a `value`, with 1 to 128 printable ASCII characters and at least one non-space. End with `expectText`. The Go runner checks ordering, dependencies and scope after decoding.
- Optional `assets` name up to 16 distinct additional paths on the same origin. The HTTP path policy applies to every path. No queries or fragments. Limit each resource to 2 MiB and each task to 32 intercepted requests and 8 MiB of content.
- The original SHA-256 algorithm also covers the browser steps and asset order. The browser name is a separate launch permission. Browser results add `browser`, `steps` and, on a step error, one-based `failedStep`. These fields are omitted on HTTP results to preserve existing summary checksums. A retest must use the saved browser name.

## Americano 1.2

The [two-page example](../../packages/contracts/examples/americano-journey.v1.2.json) uses a separate `journeyPlanSchema` and retains the size, timeout, dependency, origin and asset limits of 1.1. All limits apply to the whole journey, including subsequent pages. The new version adds these actions to fill, click and expectText.

| Action        | Input and behavior                                                                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| follow        | Match a visible link by testId. The value is the exact next path on the approved origin. Accept one top-level document or matching same-document transition. |
| select        | Set one enabled option by its exact synthetic value, emit input and change events, and check the resulting value.                                            |
| expectVisible | Require a visible element. Omit value.                                                                                                                       |
| expectValue   | Check a supported text field or single select against an exact value.                                                                                        |
| expectChecked | Compare a radio or checkbox with the string `true` or `false`.                                                                                               |

End a journey with an assertion. Preserve the original 1.0 and 1.1 readers and hashes. To migrate, change the version, add the approved actions and preview the new digest. Existing reports do not authorize a new version. Result fields and the summary format remain unchanged. Schema validation describes structure. The Go engine checks paths, step order and runtime permissions.

## Americano app plans 1.3

The [application example](../../packages/contracts/examples/americano-app.v1.3.json) uses `suitePlanSchema` and `AmericanoAppPlan`. Build creates `dist/americano-app.v1.3.schema.json` in the contracts package. The 64 KiB input limit remains in force. The runner verifies all entry bytes, scope and dependency order before execution. See the [application guide](../testing/app-checks.md) for task fields, deadlines and permissions.

Versions 1.0 through 1.2 keep their original normalized field order and approval hashes. To migrate an HTTP task, change its kind to `api`, use profile `americano` and set version `1.3`. Replace any redirect expectation with a direct endpoint check. Browser tasks retain version 1.2 actions. Explicitly add any approved lifecycle and session prerequisites. Review and authorize the new plan and perform a fresh full run. Changing a script means reviewing the script, replacing its entry hash, previewing again and approving the changed plan.

The documented 1.3 menu example has new fingerprints for its build and server files. Comments count toward the file fingerprint. If you used an earlier copy, review the two files and the matching example together, preview again and approve a fresh full run. The schema and the eight expected results are unchanged. Other plans that use unchanged files keep their existing fingerprints.

Version 1.3 plans extend summary schema 1 with `kind` on each result. For builds the expected exit is always zero. Build rows omit HTTP statuses and include `exitCode` when the process exited. All other rows retain `expectedStatus`. Old readers that require an HTTP status for every task must be upgraded to open these summaries. The new viewer and CLI retain the previous summary encoding for older plans. Retests include dependencies and reauthenticate from scratch. No credential, cookie, response body, command arguments or child output is part of the evidence.

## Visual browser tasks in 1.4

The [reference plan](../../packages/contracts/examples/americano-visual.v1.4.json) is validated by `visualPlanSchema`, the generated `dist/americano-visual.v1.4.schema.json` and the Go reader. Use `AmericanoVisualPlan` for the TypeScript type. Version 1.4 extends the 1.3 task set. On browser tasks only, add `audit: true` or a `visual` object with mode `capture` or `compare`. Either option permits omitting steps for a load-only check. Existing interactions still require a final assertion. Comparison requires a baseline run ID, PNG SHA-256 and an integer maximum change count. All are included in the normalized approval digest.

To migrate, keep every existing assertion, set the schema version to 1.4, opt into the intended checks and run a fresh preview. Review the new digest and obtain separate screenshot and save grants for any images. Capture a trusted reference, then make a second reviewed comparison plan. Prior approval hashes and readers for 1.0 through 1.3 are preserved. Retests must use the exact comparison plan and the same baseline. See the [walkthrough](../testing/visual-checks.md).

Summary schema 1 adds optional `audit` and `capture` flags, `issues` with fixed codes and counts, and `visual` with a PNG digest. Comparison metadata includes `changedPixels`, `maxChangedPixels` and a `diffSha256` when pixels differ. Missing capture evidence never produces a successful capture result. New fields are omitted for earlier plans. Upgrade old viewers before reading summaries that include these fields. PNGs live only in the run directory.

## Guided form visits in 1.5

The [tasting example](../../packages/contracts/examples/americano-forms.v1.5.json) uses `formPlanSchema`, `AmericanoFormPlan` and `dist/americano-forms.v1.5.schema.json`. Its normalized Go SHA-256 is `ebe2731480f698bbeb1b36884f6f3d567f81488cb50d71a8297d95fa7e6a44d7`. The [compatibility test](../../engine/contract_test.go) pins this example. Preview the actual file before granting any run.

Version 1.5 is a browser-only contract for one to four Americano tasks. Each task requires `audit: true`, HTTP GET with expected status 200, one to twelve steps and at most sixteen named local assets. The Go runner also enforces a final assertion, exact routes, unique identifiers, dependency order, a 15-second task limit and the existing 64 KiB plan limit. Schema validation alone never grants permission.

- Retain the 1.2 actions. `fill` and `expectValue` also support eligible email, URL and number inputs. Known private inputs are excluded. `toggle` names a native details summary. `expectHidden` requires an existing, hidden element. `expectRequired` accepts the strings `"true"` or `"false"`.
- `expectValidity` takes `valid` or `invalid` for the combined browser and page marker, or a specific [ValidityState](https://developer.mozilla.org/en-US/docs/Web/API/ValidityState) flag. Supported flags are `valueMissing`, `typeMismatch`, `patternMismatch`, `tooShort`, `tooLong`, `rangeUnderflow`, `rangeOverflow`, `stepMismatch`, `badInput` and `customError`. Review app-only checks separately.
- `submit` takes only a test ID for a submit control. A selected rehearsal needs separate permission on every run, including retests and dependencies. The browser checks native validity and delivers a local event. The plan cannot specify a submission destination or payload. See the [walkthrough](../testing/form-journeys.md).

To migrate a compatible browser visit, keep all assertions, opt in to each page audit, set version 1.5 and preview the edited plan again. Keep load-only visits, images and application tasks on 1.4. If those tasks are prerequisites, keep the original plan and design a separate disposable form exercise. Versions 1.0 through 1.4 keep their readers, action sets and approval hashes. Updating the CLI and contract reader is required before opening a 1.5 plan.

The CLI options `--forms` and `--suggest` are outside the plan. In 1.4 they describe the last inspected screen. In 1.5, `forms[taskId].changes` also records step zero and the inspected steps, using page-local `fieldId` values and optional `added`, `removed` and `changed` lists. `partial` marks an incomplete comparison and `newPage` resets identity. These fields and `suggestion` are absent from saved summary schema 1 and MCP results.

## Validation and business rules in 1.6

The [group size example](../../packages/contracts/examples/americano-rules.v1.6.json) uses `rulePlanSchema`, `AmericanoRulePlan` and `dist/americano-rules.v1.6.schema.json`. Its normalized Go SHA-256 is `d131dd98bbd96aa651a909c7901ee2c1d52f9396bfcfc25c315096429e7db133`. The [compatibility test](../../engine/contract_test.go) pins it. Preview each actual file to obtain its approval fingerprint.

Version 1.6 keeps the 1.5 task, origin, action, permission, audit and size limits. Zod and the generated schema require `ruleCase` on every task. The owner chooses `valid`, `invalid` or `boundary`. The Go policy additionally checks the last step and its relationship to the case. Earlier assertions stay mandatory.

- `expectValidity` compares the field with `valid`, `invalid` or a specific [ValidityState flag](https://developer.mozilla.org/en-US/docs/Web/API/ValidityState). A valid example must expect `valid`. An invalid example must expect a rejection. A boundary may expect either. For a general rejection, `aria-invalid="true"` counts too. A named flag must itself be true, including when multiple flags apply.
- `expectText` or `expectValue` checks the approved literal. An error message can be the intended outcome of an invalid example. The case label alone never inverts a comparison.
- To migrate a 1.5 plan, retain its assertions, set `schemaVersion` to `"1.6"`, label each example and finish each task with one of the three comparisons. Add an explicit comparison after a visibility check if needed. Review the edited file again. Keep earlier plans on 1.0 through 1.5 to retain their existing readers and fingerprints. Earlier versions reject `ruleCase`.

Saved summary format 1 gains a `rule` object on every 1.6 task, including blocked tasks. Its fields are `case`, `expected` and `observed`. Observed validation reports a native reason, `valid` or `ariaInvalid`. Text and value comparisons record `approvedText` or `approvedValue` on a match and `differentText` or `differentValue` otherwise. An incomplete comparison records `notChecked`. The HTTP status stays separate. The CLI and viewer must support these new fields before opening a 1.6 run. Retests require the original case and expectation and repeat the comparison on a fresh page. See the [worked examples](../testing/business-rules.md).

## Rendered workflows in 1.7

The [coffee order](../../packages/contracts/examples/americano-workflow.v1.7.json) uses `workflowPlanSchema`, `AmericanoWorkflowPlan` and `dist/americano-workflow.v1.7.schema.json`. The [Go compatibility test](../../engine/contract_test.go) pins the normalized SHA-256 to `eb648e1133f1cdcaf29830a26142c0d265a7e368025b6e85f9406163c5103240`. Preview your actual file for approval.

The 1.7 contract extends the audited 1.5 browser task. All one to four tasks require a distinct `errorTestId` within each visit. This is a single test ID, never a CSS expression. It cannot name a step target. The runner checks the order and content of the one to twelve steps. The first and last must be `expectText`, which can be the same step on a single screen. Each text check needs a printable, nonempty ASCII value of at most 128 characters without surrounding spaces. Asset, origin, submit and time limits remain unchanged. Screenshots, rule cases, API requests and startup commands stay in separate plans.

To migrate a compatible 1.5 visit, retain its assertions, add the required visible checks and error marker, and set `schemaVersion` to `"1.7"`. Preview the whole file again. Earlier versions retain their behavior and hashes. The schema describes structure. Only the runner checks action order, the distinct marker, route scope and execution permission.

Summary format 1 gains `workflow` on every 1.7 row, including blocked rows. For example, `{"checkpoints":[1,3,5,7],"matched":3}` confirms steps 1, 3 and 5. Steps are one-based, strictly increasing and bounded by the task. When a step fails, only earlier checkpoints can match. A pass needs all confirmations and a successful page audit. A visible error yields `SCREEN_ERROR` even on an interaction. A busy or fleeting result can yield `SCREEN_UNSETTLED`. The HTTP status remains separate. Page text, error messages and markers stay out of the report. Older strict viewers require an update to open these summaries. A retest compares the checkpoint positions to the approved plan and repeats the selected visits. See the [walkthrough](../testing/rendered-workflows.md).

## Recording menus in 1.8

The [practice menu](../../packages/contracts/examples/americano-recording.v1.8.json) uses `recordingPlanSchema`, `AmericanoRecordingPlan` and `dist/americano-recording.v1.8.schema.json`. The [Go compatibility test](../../engine/contract_test.go) pins the menu hash to `a84ab43addcbb859b07e7e1fb1b3d320e1324b065ccf850ff0dda268b40f6d75`. Preview the actual file for approval.

A menu has one required audited browser task with no dependencies. Retain the 1.7 local GET, asset, status, timeout and error marker rules. Supply exactly two `expectText` steps and one to ten `choices`. Each choice has a short, distinct label, a test ID and one of `fill`, `select`, `click` or `toggle`. Only the first two take a synthetic value. Labels start with a letter or digit and use at most 48 ASCII letters, digits, spaces, periods, underscores or hyphens. The runner also checks trimming, uniqueness ignoring case, marker separation, scope and control eligibility.

To adapt a compatible 1.7 visit, copy it to a new file. Keep the opening and closing results, move the permitted intermediate actions into `choices` and name each one. Keep workflows with additional assertions, navigation or submission in 1.7. The version and menu order participate in the hash. Earlier plans keep their behavior and fingerprints. Validation alone grants no visit.

The CLI records one to ten distinct one-based choices, in the order selected, during a three-minute visit. The [local recording](../../engine/internal/evidence/recording.go) uses its own format 1 with a random 16-byte nonce, menu digest, browser and ordered `{choice, targetSHA256}` entries. Its ID is the first 32 hex characters of the canonical file’s SHA-256. Only the full replay fingerprint can approve the sequence. The reader verifies the exact bytes and original menu again before replay. The CLI expands the sequence between the two fixed checks and applies the original task timeout.

A saved replay uses summary format 1. The report’s `sha256` identifies the approved replay. For two actions, `workflow.checkpoints` is `[1, 4]`. A control identity mismatch at step 2 or 3 yields `BLOCKED`, `REPLAY_TARGET_CHANGED`, one confirmed result and an `INCOMPLETE` verdict. A retest needs the same recording and replay approval. Older strict readers may reject the new code. See the [walkthrough](../testing/record-replay.md) for an example.

## Local run records

The Espresso plan contract and its hash are unchanged. The CLI report adds `totalTasks` and, when applicable, `runId`, `retestOf` and `selected`. Only a saved run receives a new ID. The selected IDs describe the explicit request. Results include freshly executed prerequisites and blocked tasks in execution order.

Local summary schema 1 is a Go CLI storage format under `.brewqa/runs/<run-id>/`. It is separate from the shared plan schema. The JSON contains `schemaVersion`, `engineVersion`, UTC start and finish timestamps, the report and a lowercase SHA-256 checksum over the compact Go JSON with the checksum field omitted. Keep the original bytes. Readers reject altered encodings, unsupported versions, mismatched IDs and summaries over 64 KiB. A checksum detects accidental edits. Anyone with write access can recompute it.

Each JSON line in `events.jsonl` contains the run ID, sequence starting at 1, time and type. The `started` event includes the reviewed hash and any parent ID. Each `result` carries a single task result. The `finished` event records the verdict. The HTML view and log are never read as instructions. Retests resolve task IDs against a freshly validated and explicitly approved plan, compare the original hash, required flags and expected statuses, and use no cached outcomes.

## Planned extensions

- A run links a plan hash, engine version, app fingerprint, environment, timestamps and coverage.
- A result tracks attempts, elapsed time, expected and observed behavior, typed errors and evidence references.
- A finding carries a stable ID, severity, confidence, affected area, reproduction steps and test IDs.
- An event carries run ID, monotonic sequence, time, task and redacted payload.

Keep the old reader and fixtures during an explicitly documented transition.
