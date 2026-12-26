# Local project regression checks

These eleven profiles use operator-selected local inputs. They let you confirm that BrewQA recognizes the correct outcome and also catches a known bad outcome. They work without a live site, a test account or a database. No customer checkout, compiled bundle or run evidence is committed here.

| Profile            | What runs                                                                            | Expected result                                                                                                                                                    | Control that must fail                                                                |
| ------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------- |
| `invoice`          | Two inert fragments extracted from the built Get Invoice landing page                | The heading matches and the pause checkbox switches on                                                                                                             | Expecting it to remain off fails on the final step                                    |
| `editor`           | Get Invoice's actual `InvoiceFields` component in a synthetic React form             | Expand two sections to go from 26 to 33 to 37 fields. Close them to reach 30 then 26. A second line adds six controls. Its removal keeps the original description. | Expecting one line after adding another fails on the final step                       |
| `discount`         | Get Invoice’s editor, validator and line calculation                                 | Two USD 20 units total USD 36.00 after 10% off, USD 0.00 at 100%, and trigger the percentage error at 100.01%                                                      | Expecting USD 35.99 after 10% off fails                                               |
| `invoice-workflow` | Get Invoice’s line editor and discount message                                       | Confirm Add line item, USD 40.00 and USD 36.00 in order                                                                                                            | A 100.01% discount shows the marked error on step 9                                   |
| `invoice-replay`   | Get Invoice’s editor with seven recorded actions                                     | Enter the price before the quantity and confirm USD 36.00                                                                                                          | Changing the quantity label blocks step 7 before input                                |
| `student`          | Evolve AI’s `StudentForm` component with the app’s validation and no account service | The empty form flags three fields. A valid name and malformed email leave two errors. Correcting the email leaves only the password error.                         | Expecting the corrected email to remain invalid fails on the final step               |
| `name`             | Evolve AI’s student name validation                                                  | After the form checks the empty password, Sam and Jo have no name error and J is marked invalid                                                                    | Expecting J to pass fails                                                             |
| `student-replay`   | Evolve AI’s student form with two recorded actions                                   | Fill the email before the name and verify both sample answers arrived                                                                                              | Changing the name label blocks step 3 before input                                    |
| `exam`             | The Evolve AI exam app's compiled local entry module mounted in a minimal shell      | The access error route displays the expected alert                                                                                                                 | A missing route returns HTTP 200 in the shell but triggers a console error in the app |
| `exam-workflow`    | Evolve AI’s built confirmation and error routes                                      | The confirmation heading appears on `/submitted`                                                                                                                   | The error alert stops `/error` at step 1, despite HTTP 200                            |
| `form`             | An anonymous reconstruction of native controls from one literal TSX form             | Visible and required counts match your independent expectations and labels pass the audit                                                                          | Adding one unlabeled field triggers exactly one missing-label finding                 |

The [CLI field inventory](../docs/testing/form-discovery.md) is available independently of these developer checks.

## Before you run

Use the [BrewQA development setup](../README.md) with a supported Chrome, Chromium or Edge installation. Run from the BrewQA root. Choose a trusted local source tree and review the selected files. Use only builds prepared for local testing without production credentials or customer data. The two exam and seven component profiles execute the chosen JavaScript in a fresh, restricted browser. Do not use this as a sandbox for untrusted code.

The commands below preview the requested checks. Use absolute directory paths. The root for the exam profile is the Vite frontend package inside the workspace.

```sh
pnpm test:projects --profile invoice --root /path/to/get-invoice --browser chrome
pnpm test:projects --profile exam --root /path/to/evolve/Evolve-Exam --browser chrome
pnpm test:projects --profile form --root /path/to/next-app --source app/apply/page.tsx --fields 6 --required 3 --browser chrome
```

After reviewing the requested actions and inputs, repeat **the same command** with `--approve REVIEWED_SHA256`. Replace the placeholder with the preview's digest. Confirm the expected counts independently. A changed file, browser, root, expectation or task changes the digest. To cancel, do not approve. For `student` and `name` only, add `--allow-submit` as a second, explicit grant. For the two replay profiles use `--allow-replay` instead. The submission rehearsal delivers an event to the isolated form handler. The password stays empty and an unexpected acceptance fails the check.

The runner builds the local BrewQA CLI, runs bounded discovery on the chosen root and uses a temporary directory for its plan. It binds an ephemeral IPv4 loopback port and serves only the selected in-memory pages and optional module. The plan must match the approved checks with that origin before the CLI receives its own reviewed hash. No app server, package script, login, native form request, screenshot or report upload is requested. The server and temporary run directory are closed on success and on ordinary errors.

Each profile includes a required negative control. Ordinary controls must return `NOT READY` for the expected reason. Replay controls must block a changed action with `INCOMPLETE` at the specified step. The outer command succeeds only when both the expected results and the deliberate problem match. Missing browsers, unexpected errors, extra omitted fields and unrelated page changes fail the regression run.

## Prepare the editor fixture

This optional test uses the local Get Invoice component, its existing dependencies and the [fixture entry](invoice-editor.mjs). The entry attaches test identifiers, supplies synthetic state and prevents submission. Build the fixture separately after reviewing the checkout. The example uses an existing esbuild CLI (tested with 0.25.1) as a standalone compiler. BrewQA adds no package or lifecycle script for it. The `discount` and `invoice-workflow` profiles use the same editor bundle. Both student profiles use the same compiler. The other four profiles do not require esbuild.

From a shell with `BREWQA` and `INVOICE` pointing to the two absolute checkout directories and `ESBUILD` pointing to the reviewed binary, run the following. Output goes to BrewQA's ignored local directory. Rebuild when the component or dependencies change.

```sh
cd "$INVOICE"
"$ESBUILD" --bundle --platform=browser --minify --jsx=automatic --loader=js --tsconfig-raw='{}' --legal-comments=none --outfile="$BREWQA/.brewqa/project-bundles/invoice-editor.js" < "$BREWQA/projects/invoice-editor.mjs"
cd "$BREWQA"
pnpm test:projects --profile editor --root "$INVOICE" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
pnpm test:projects --profile discount --root "$INVOICE" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
```

On Windows the equivalent build from the Get Invoice checkout uses PowerShell variables containing the same paths.

```powershell
Get-Content -Raw -LiteralPath "$BREWQA/projects/invoice-editor.mjs" | & $ESBUILD --bundle --platform=browser --minify --jsx=automatic --loader=js '--tsconfig-raw={}' --legal-comments=none "--outfile=$BREWQA/.brewqa/project-bundles/invoice-editor.js"
```

## Prepare the student fixture

Set `EVOLVE_MAIN` to the absolute path of the reviewed `Evolve-main` package. Use the same `ESBUILD` and `BREWQA` variables as above. The [fixture entry](evolve-student.mjs) names the real controls for testing. The source alias is local to this build. This exercise does not load the application router or a registration service.

```sh
cd "$EVOLVE_MAIN"
"$ESBUILD" --bundle --platform=browser --minify --jsx=automatic --loader=js --tsconfig-raw='{}' --alias:@=./src --legal-comments=none --outfile="$BREWQA/.brewqa/project-bundles/evolve-student.js" < "$BREWQA/projects/evolve-student.mjs"
cd "$BREWQA"
pnpm test:projects --profile student --root "$EVOLVE_MAIN" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
pnpm test:projects --profile name --root "$EVOLVE_MAIN" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
```

The equivalent build from the `Evolve-main` directory in PowerShell is below.

```powershell
Get-Content -Raw -LiteralPath "$BREWQA/projects/evolve-student.mjs" | & $ESBUILD --bundle --platform=browser --minify --jsx=automatic --loader=js '--tsconfig-raw={}' '--alias:@=./src' --legal-comments=none "--outfile=$BREWQA/.brewqa/project-bundles/evolve-student.js"
```

Check that only the name and email are filled. Review the snapshot fingerprint, then repeat the preview command with `--approve REVIEWED_SHA256 --allow-submit`. The runner checks both the field counts and the app’s error markers. A required count of zero means the page did not declare HTML or ARIA requirements. The app still rejects missing answers.

## Check the rule, then check the failure

The [rule profiles](../docs/testing/business-rules.md) have independent previews. The `discount` profile enters synthetic details in the editor, confirms the initial USD 40.00 total and changes the discount. The fixture passes the real calculation to the editor and displays the validator’s own discount error. This tests the rule without invoking Save. The `name` profile leaves the password blank and waits for its error before checking the name. This avoids counting an untouched field as accepted.

Read `rules` in the final local output in plan order. The first three examples must match, including the expected rejection. The last is the deliberate mistake. A different field error, an unchecked example or a failure at a different step fails the profile.

## Workflow checks

Use the [visible results guide](../docs/testing/rendered-workflows.md) to learn what a checkpoint means. The editor profile uses the bundle built above. The exam profile reads the existing local exam build. Preview each profile first.

```sh
pnpm test:projects --profile invoice-workflow --root "$INVOICE" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
pnpm test:projects --profile exam-workflow --root /path/to/evolve/Evolve-Exam --browser chrome
```

After review, repeat each command with its own `--approve REVIEWED_SHA256`. Neither profile needs a submission grant. The output lists `workflows` in plan order and the control’s `failedStep`. Both visits must return HTTP 200. A missing element or an unrelated console error cannot satisfy either control.

- **Get Invoice** starts with the editor’s Add line item button. Entering two units at USD 20 shows USD 40.00. A 10% discount gives USD 36.00. In a fresh draft, 100.01% triggers the validator’s error during the discount step. The fixture exposes that message without saving the draft.
- **Evolve AI** loads the built `/submitted` page directly and checks its heading. With the same expectation, `/error` must fail on the app’s alert. A local observer adds identifiers to the existing heading and alert. No test is submitted. The older `exam` profile separately checks that the denial has the expected wording.

## Recording checks

Build the [editor](#prepare-the-editor-fixture) and [student](#prepare-the-student-fixture) bundles first. These exercises use the same local components. Preview each one from the BrewQA root.

```sh
pnpm test:projects --profile invoice-replay --root "$INVOICE" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
pnpm test:projects --profile student-replay --root "$EVOLVE_MAIN" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
```

Check the synthetic inputs, the numbered order and the deliberate label change. If you agree, repeat each command with its own `--approve REVIEWED_SHA256 --allow-replay`. This permission covers the listed order and the two replay attempts. The harness sends only those numbers to the CLI, checks the redacted review against the exact order, labels, actions, browser and address, then uses the separate replay fingerprint. It discards the temporary recording on exit. To choose the order yourself, use the [interactive exercise](../docs/testing/record-replay.md).

- **Get Invoice** uses `1, 3, 2, 4, 6, 5, 7`. Enter a sample invoice number, buyer, studio, description, unit price, quantity and discount. The opening Add line item button and final USD 36.00 total give two visible confirmations. In the second replay the quantity keeps its ID but has a different accessible label. Step 7 must stop before editing it.
- **Evolve AI** uses `2, 1`. Enter a sample email before the name. The fixture checks the actual controls and displays “Both samples present” when both match. It leaves the password empty and never triggers submission. Changing the name’s accessible label must stop step 3. This verifies field entry. The separate student and name profiles exercise validation.

Both controls serve the same address and return HTTP 200. The browser must report `REPLAY_TARGET_CHANGED` with exactly **one of two** results confirmed. A missing script or console error cannot satisfy the check.

## Security evidence for two forms

On 22 December 2026 we reviewed two isolated form builds offline. We rebuilt each test bundle with the compiler and entries above and confirmed it matched the previously exercised bundle byte for byte. For each form, the reviewer read one component, its test bundle and the corresponding package manifest. Temporary copies were removed after review.

| Form                  | Source                | Browser asset       | Manifest              | Advisory report | Control observations |
| --------------------- | --------------------- | ------------------- | --------------------- | --------------- | -------------------- |
| Get Invoice `2b99885` | Invoice editor fields | Editor test bundle  | App package           | Missing         | Missing              |
| Evolve AI `cada16b`   | Student form          | Student test bundle | Main frontend package | Missing         | Missing              |

Both commands reported **3 of 5** categories evaluated for each form. The selected files raised no warnings. The release result remained `INCOMPLETE`. These counts apply only to these local inputs. No deployed application was examined.

To repeat the exercise, prepare a separate private folder for each build with the approved component as `component.tsx`, its matching test bundle as `fixture.js` and its original `package.json`. Use regular files and keep them outside version control. From the BrewQA root, use the [local CLI](../engine/README.md) and replace `/path/to/one-form` with that folder.

```sh
./engine/bin/brewqa security --root /path/to/one-form --source component.tsx --bundle fixture.js --manifest package.json
./engine/bin/brewqa readiness --root /path/to/one-form --source component.tsx --bundle fixture.js --manifest package.json
```

Leave the other categories missing until you have an approved dependency report and [isolated control observations](../docs/testing/security-review.md#read-the-control-evidence) from that build. The café fixture belongs to a separate exercise.

## Dependency and control evidence

On 23 December 2026 we repeated both reviews above with the same revisions and rebuilt bundles. The two previously missing inputs brought each review to **5 of 5 categories**. Read the warnings and release decision separately. Detailed results, package names, data and project-specific test setup stay outside this repository.

1. We compared each root `pnpm-lock.yaml` with a complete local [OSV-Scanner report](../docs/testing/security-review.md#check-a-pnpm-lockfile-offline) using the 23 December npm database. We matched every locked package name and version before reducing the report to ratings. A workspace comparison includes development tools and can cover more than one service. It leaves independent lockfiles and other ecosystems outside its scope.
2. We made two successful reads of different invented records in a disposable PostgreSQL 17 database. The [observation helper](query-evidence.mjs) counted distinct templates and values passed separately. We checked the returned record for each call, discarded the inputs and removed the temporary database.
3. We compared three identities and exercised the selected local counter up to its documented allowance, one call beyond it and once more after advancing a test clock. Each control covers the selected operation only.

| Test context | Database observation                                                      | Access comparison                                                                    | Request allowance                                                       |
| ------------ | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------- |
| Get Invoice  | Document reads under a restricted role and local row policies             | Owner, another account and signed-out visitor using test sessions                    | Preview handler with an inert renderer and a per-process counter        |
| Evolve AI    | Student reads through a client generated from the project's Prisma schema | Administrator, member and signed-out visitor at an administrator middleware boundary | Mounted middleware using an in-memory replacement for its counter store |

For a new review, start from the same approved files as the first exercise. Add the matching `audit-summary.json` and a numeric `controls.json` from your own isolated tests. Choose the access policy and expected limit from the application's requirements. For example, the following command assumes a private document check and a limit of twelve. Use `--access admin` only for an administrator-only comparison.

```sh
./engine/bin/brewqa security --root /path/to/one-form --source component.tsx --bundle fixture.js --manifest package.json --audit audit-summary.json --controls controls.json --access owner --limit 12
```

Replace `security` with `readiness` to review release blockers and open checks. These tests do not exercise a hosted identity provider, the deployed database, shared counters across servers or an entire application. The [self-contained example](../docs/testing/security-review.md#try-a-complete-review-with-a-blocker) uses invented data and runs without either checkout.

## Scope and limits

- The landing-page check reads `.next/server/app/index.html` and selects the expected heading and checkbox structure. It does not load the rest of Next.js. The editor uses the supplied bundle. The digest identifies the selected bytes. Verify build provenance separately.
- The exam check reads `dist/index.html` and one referenced `/assets/*.js` entry. It omits external scripts and styles. A fixed observer gives the existing alert a test identifier. The negative check detects a console error on the missing route. It does not establish the text of the missing page.
- The form check expects a Next.js app with a discoverable home page. Supply one relative TSX path under `app`, `src`, `pages` or `components`. BrewQA's existing TypeScript parser reads the file without importing it. Only native form structure and selected literal attributes are reconstructed. Real labels, identifiers, values, handlers, options and styles are not served. Custom components and CSS visibility cannot be verified this way. Use an approved rendered audit for runtime behavior.
- The HTML and TSX inputs are limited to 256 KiB each and a bundle to 2 MiB. Linked input files and directories below the root are refused. Keep checkouts stable during review. Do not point checks at production or treat a passing sample as release approval.

## Linked retest checks

On 24 December 2026 we used Windows Chrome with Get Invoice `2b99885` and Evolve AI `cada16b`. The five standard profiles confirmed 11 expected cases and caught five deliberate mismatches. In a separate [guided retest](../docs/testing/project-connection.md#retest-a-saved-check) exercise, we kept each plan and address fixed, repeated one check per profile and compared the two saved summaries in both opening orders across the five pairs.

| Local profile                    | Earlier observation                                                                   | Targeted retest                                                                                               |
| -------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| Get Invoice · `invoice-workflow` | A temporary warning in the test shell stopped step 9 with two of three confirmations. | Removing the warning allowed all three confirmations. The separate over-limit case stayed outside the retest. |
| Evolve AI · `exam-workflow`      | A temporary alert in the test shell blocked confirmation at step 1.                   | After removing the alert the confirmation matched. The separate error route still needed review.              |
| Get Invoice · `editor`           | Adding a row passed.                                                                  | The same check passed again.                                                                                  |
| Get Invoice · `discount`         | An intentionally wrong total failed at step 9.                                        | With no change, the same incorrect expectation still failed.                                                  |
| Evolve AI · `student`            | The corrected email passed with the password left empty.                              | The approved local rehearsal passed again.                                                                    |

The two temporary warnings were controlled test conditions. Neither app needed a source edit. Cancelling both workflow retests produced no new report. The approved repeats left all five earlier summaries unchanged. The viewer rejected a wrong pair and changed files without sending the reports. No production service, invoice save, account creation or exam submission was involved.

## Local verification record

On 24 December 2026 we repeated five profiles through the [private connection review](../docs/testing/project-connection.md) in Windows Chrome. The ordinary regression commands and the guided route each confirmed the same 11 expected cases and caught the same five deliberate problems. These are two paths through the same cases.

| Local revision        | Profiles                                 | What the guided run confirmed                                                                                                                     |
| --------------------- | ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Get Invoice `2b99885` | `editor`, `discount`, `invoice-workflow` | Seven expected cases, two text mismatches and a discount warning that stopped the visit at step 9.                                                |
| Evolve AI `cada16b`   | `student`, `exam-workflow`               | Four expected cases, a field validation mismatch and an exam error screen at step 1. The student form needed its own submit rehearsal permission. |

To repeat the guided route, use the reviewed inputs above. Pass each prepared suite to [previewServer](run.mjs). Inside its callback, write the [planFor](snapshots.mjs) result for that exact address to a disposable folder. Keep the server open while running `brewqa connect` with that folder, relative file, address and `--browser chrome`. Compare each result with the original profile. The deliberate final problem should yield `NOT READY`. Run the exercise with invented data only.

Cancelling the invoice and student reviews started no checks and saved no report. Changing the exam plan before approval blocked execution. Only the two approved workflow exercises saved local results. No live service, invoice saving, student registration or exam submission was involved.

On 20 December 2026, Windows Chrome ran the eight profiles below and [both recording checks](#recording-checks) on Get Invoice `2b99885` and Evolve AI `cada16b`. The ten profiles passed 18 expected cases and caught ten deliberate problems. Both replays confirmed the two visible results, then stopped at the intended field in the changed versions. The individual recording visits are setup for the replays and do not add to the case count. The separate private form was outside this run.

On 20 December 2026, Windows Chrome ran the [two new workflow profiles](#workflow-checks) alongside the six profiles below. In that eight-profile run, 16 expected cases passed and eight deliberate failures were detected. The invoice workflow confirmed steps 1, 8 and 10. The control stopped at step 9 with two results confirmed. The exam confirmation passed and the error page stopped at step 1 with zero confirmed. Both controls returned `SCREEN_ERROR`. The five component profiles contributed 107 observations. The separate private form was outside this run.

In the earlier runs on 18 and 20 December 2026, Windows Chrome passed 14 expected cases and detected six deliberate failures per run on [two local checkouts](../docs/engineering/third-party-sources.md#checking-real-projects-by-choice). The four component profiles checked 96 observations in their successful cases, including the initial screen of each task. An observation counts a step even if the page looks the same.

| Source and profile                 | Verified behavior                                                                                                                                                                              | Deliberate failure                   |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| Get Invoice `2b99885` · `editor`   | 25 observations. Optional fields opened and closed. One, two and one invoice lines showed 26, 32 and 26 visible controls. The original description survived. File controls received questions. | `TEXT_MISMATCH` at step 6            |
| Get Invoice `2b99885` · `discount` | 30 observations. The 10% and 100% totals matched. The validator rejected 100.01% with its percentage error.                                                                                    | `TEXT_MISMATCH` at step 9            |
| Get Invoice `2b99885` · `invoice`  | The heading matched and the motion control changed from off to on.                                                                                                                             | `CHECKED_MISMATCH` at step 4         |
| Evolve AI `cada16b` · `student`    | 23 observations. Three visible fields stayed on screen while the number of errors fell from three to two to one. The password received a question and was never filled.                        | `VALIDITY_MISMATCH` at step 11       |
| Evolve AI `cada16b` · `name`       | 18 observations. The app marked a single letter invalid. Names with two and three letters showed no name error.                                                                                | `VALIDITY_MISMATCH` at step 5        |
| Evolve AI `cada16b` · `exam`       | The built local error route displayed the expected alert.                                                                                                                                      | `CONSOLE_ERROR` on the missing route |

The earlier four-profile run on 17 December also checked an anonymous private form against independent counts. That separate form was outside both later runs. The current editor exercise covers the previously untested collapsed sections. The runner allows same-URL router initialization and continues to block frame changes and unapproved URL changes.

CI uses synthetic fixtures for protocol, scope, privacy and failure tests. The external profiles are deliberately opt-in. No check here demonstrates authenticated access, invoice creation, exam submission, server behavior, security controls or production readiness.
