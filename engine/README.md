# BrewQA development CLI

Use Go 1.26.12 or a newer patched release. Run `go version` inside this directory before building. The module recommends Go 1.26.12 for the HTTP standard library fixes. On an offline machine, preinstall that toolchain. Rebuild any earlier development binary to pick up the fixes.

Build once to preserve the native exit code when scripting.

```sh
go build -trimpath -o ./bin/brewqa ./cmd/brewqa
./bin/brewqa --version
./bin/brewqa doctor --root ../apps/web --json
./bin/brewqa discover --root ../apps/web --json
```

On Windows use [the PowerShell instructions](../INSTRUCTIONS.md). Omit `--json` for readable text. The JSON envelope has `version`, `command` and one of `capabilities`, `project`, `security`, `readiness`, `result`, `review`, `report` or `error`. These development records may change.

## Review project access in a browser

With the local BrewQA preview running on port 3000, use this command from the engine folder.

```sh
./bin/brewqa connect --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000
```

Open the private link printed in the terminal. It expires in five minutes. Check the test folder, address and instructions, then cancel or grant access once. The [walkthrough](../docs/testing/project-connection.md) explains browser selection, saving and cancellation. This interactive command does not accept `--json`, `--approve` or permission flags. Use the existing commands for automated runs.

## Inspect a project

- `doctor` verifies that the project directory opens and looks for Node, npm, pnpm, Git and a Chromium-family executable. Missing tools appear as capability flags or warnings. It never launches those programs or verifies their versions.
- `discover` reads an app or workspace. For a narrower scope pass one app directory. The default root is the current directory. Script names are filtered and sorted. Script bodies stay out of output. No project code runs.
- Next.js discovery reads App Router and Pages Router filenames, including route groups and dynamic segments. It labels candidate pages and API handlers. File names cannot establish supported HTTP methods, rewrites, middleware behavior or reachable URLs. Parallel and intercepted segments are skipped.
- React and Vite projects with an `index.html` yield a possible home page. Static inspection also recognizes absolute literal React Router paths, common Node router methods and simple request URL comparisons. It omits relative, computed and runtime routes. Mount prefixes and allowed methods need manual review. Gaps and untested candidates are distinct from passing checks. Review names before sharing output.

Workspace discovery accepts package.json workspaces arrays or packages lists, plus a simple pnpm-workspace.yaml packages block. Use literal directories or a final single-level wildcard like `apps/*`. Exclusions, recursive globs and unsupported lists stop package expansion with a coverage gap. Inspect up to 32 direct packages. Source inspection reads JS and TS files at package level and under src, app, api, routes, pages or server. It has a 256 KiB per-file limit, a 4 MiB budget per package and 512 source candidates per package. Nothing is fetched.

Discovery uses Go's rooted file access. The manifest must be a regular file up to 1 MiB. Traversal has a budget of 5,000 entries, 32 nested directories and a cooperative ten-second deadline. An exceeded limit ends inspection with an error. No dependencies are installed.

## Review local security evidence

Both `security` and `readiness` show [how much evidence was evaluated](../docs/testing/security-review.md#how-much-did-we-check). For example, the source and controls below cover two categories. The other three stay visible even when these checks succeed.

```sh
./bin/brewqa security --root ../fixtures/security --source observe.mjs --controls controls.json --limit 2
```

The [security walkthrough](../docs/testing/security-review.md) explains the expected results and how to review named source files, browser assets and dependency reports. The CLI reads existing files offline. `CHECKED` (0) applies only to the selected evidence. `REVIEW` (3) calls for investigation. `INCOMPLETE` (2) preserves warnings and points out missing evidence. No plan approval, browser, registry or running app is involved.

Use `--audit` with npm audit v2 or a [redacted pnpm summary](../docs/testing/security-review.md#check-a-pnpm-lockfile-offline). Controls default to an owner-only read. For example, `./bin/brewqa security --root ../fixtures/security --controls admin-controls.json --access admin --limit 2` compares the three test identities for an administrator-only operation.

## Review release evidence

```sh
./bin/brewqa readiness --root ../fixtures/security --controls controls.json --limit 2 --audit audit.json
```

This [release review](../docs/testing/production-readiness.md) deliberately exits 1 for a sample high-severity advisory. Omit the audit for an incomplete review (2). Add up to eight `--plan FILE --run ID` pairs and security file flags to review your own evidence. Fully covered local checks still require a release decision (3). No tests are executed.

## Check one HTTP status

Start an authorized local test service separately. From the repository root, `pnpm dev` serves the example page. In a second terminal inside `engine` run the following.

```sh
./bin/brewqa espresso --target http://127.0.0.1:3000 --path / --expect 200 --json
```

This command issues one GET with a five-second deadline. Supply an explicit HTTP origin with `localhost` (pinned to IPv4), `127.0.0.1` or `[::1]` and a port from 1 to 65535. Use only read-only endpoints on a test service you own. Even a GET can change a poorly designed application's state.

The path defaults to `/` and accepts up to 2,048 bytes of ASCII letters, digits, slash, dot, underscore, tilde and hyphen. Empty interior segments and dot traversal are denied. Credentials, queries, fragments, proxies and redirect following are excluded. The response status itself is checked, including a redirect status. The default expectation is 200. The accepted range is 200 through 599. Output omits the target, response headers and body.

| Native exit | Meaning                                                                                     |
| ----------- | ------------------------------------------------------------------------------------------- |
| 0           | Completed inspection or matching status (`PASS`)                                            |
| 1           | Received an unexpected status (`FAIL`)                                                      |
| 2           | Invalid input, unavailable project, denied scope (`BLOCKED`) or transport problem (`ERROR`) |

## Review and run an Espresso plan

Use the [two-check example](../packages/contracts/examples/espresso-dependencies.v1.json) with the local Next.js preview on port 3000. Start `pnpm dev` at the repository root. In a second terminal inside `engine`, preview the file using an explicit root and a relative JSON path.

```sh
./bin/brewqa plan --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json
```

Review both checks before proceeding. The example expects a 200 from `/`, then a 404 from `/brewqa-missing-page`. The second request is conditional on the first passing. The preview lists the origin, requests, dependencies, timeouts, required flags, execution order and SHA-256. No requests are made.

If the server and routes are authorized for testing, replace `REVIEWED_SHA256` with the hash you just reviewed. Do not copy approval from a file or automatically pipe preview output to the runner.

```sh
./bin/brewqa test --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000 --approve REVIEWED_SHA256 --profile espresso --json
```

On Windows use `.\bin\brewqa.exe`. The `test` command validates a fresh snapshot, compares the full digest and exact origin, then runs the same snapshot in memory. Any invalid task, approval mismatch or dependency cycle stops the run before a request. The hash identifies the reviewed content. It cannot establish who authorized it, verify app identity or detect changes to the app behind an origin.

The runner dispatches one GET at a time, with a 30-second overall budget and at most five seconds per task. It blocks dependents of failed or unavailable checks and continues independent work while time remains. Reports include IDs, statuses, reasons and timings without targets, paths, headers or bodies. Use non-sensitive IDs and paths. The preview contains the complete plan.

| Native exit for `test` | Result                                                                                  |
| ---------------------- | --------------------------------------------------------------------------------------- |
| 0                      | `PASSED CHECKED SCOPE` when all checks pass and at least one is required                |
| 1                      | `NOT READY` when any required status mismatches                                         |
| 2                      | `INCOMPLETE` for missing required results or cancellation, or an error before execution |
| 3                      | `REVIEW` for an optional gap or a plan with no required check                           |

A required failure takes precedence over incomplete evidence, then optional gaps. The verdict applies only to the approved assertions. The same verdicts and exit codes apply to browser checks.

## Test a Chromium interaction

An Americano 1.1 plan describes a single-page interaction on a local test app. You need an installed system copy of Chrome, Chromium or Edge. Browser startup requires both `--profile americano` and `--browser chrome`, `--browser chromium` or `--browser edge`. The program checks fixed installation locations. A browser detected on PATH by `doctor` may still be unavailable for execution. It never attaches to an existing browser or installs a driver.

Try a known failure first. From the repository root run `node fixtures/browser/serve.mjs buggy`. It serves the local practice pages and greeting script on 127.0.0.1 port 4173. In a second terminal inside `engine`, build the CLI as above and preview the [browser plan](../packages/contracts/examples/americano-browser.v1.1.json).

```sh
./bin/brewqa plan --root .. --plan packages/contracts/examples/americano-browser.v1.1.json
```

Review the page, allowed asset, test IDs, input and assertion. If you approve them, replace `REVIEWED_SHA256` with the digest from the preview. Use synthetic data only. Preview output includes every literal.

```sh
./bin/brewqa test --root .. --plan packages/contracts/examples/americano-browser.v1.1.json --target http://127.0.0.1:4173 --approve REVIEWED_SHA256 --profile americano --browser chrome --save
```

The fixture enables its button only after trusted input. The click should display **Hello, Sam!**. The buggy variant greets a stranger, so step 3 should report `TEXT_MISMATCH` and exit 1. Copy the run ID, stop your fixture with Ctrl+C, then start `node fixtures/browser/serve.mjs clean` from the repository root. Recheck your approval and use the same digest and browser.

```sh
./bin/brewqa retest --root .. --plan packages/contracts/examples/americano-browser.v1.1.json --target http://127.0.0.1:4173 --approve REVIEWED_SHA256 --profile americano --browser chrome --run RUN_ID --only greeting --save
```

The corrected fixture should pass. Stop the fixture when finished. Omit `--save` to avoid persistent reports. A fresh temporary browser profile is still required for every task.

### Supported interactions

- Target exactly one visible HTML element using its `data-testid`. Use stable, non-sensitive IDs. Each step waits up to two seconds within the task deadline.
- `fill` selects a writable text or search input or textarea and inserts synthetic text. `click` uses pointer events on an unobstructed button or checkbox. Form submit controls, password fields and file pickers are outside this flow.
- In 1.1 finish with `expectText` to compare visible text, trimmed at the edges, with the approved value. Console errors, uncaught exceptions and failed assertions fail a required check. A policy denial, missing browser or infrastructure failure leaves the result incomplete.
- In 1.1 only the initial HTML page and explicitly listed script, stylesheet and raster image paths can be fetched. Use a self-contained page or list its assets. Network APIs, redirects, extra navigations, frames, authentication, downloads and writes are outside this version. The runner adds a restrictive content policy. Apps that depend on these capabilities may render differently.
- Reports show the browser, step count and failing step where applicable. They omit selectors, typed values, page content and raw console output. No screenshots or traces are taken.

See the [scope and size limits](../docs/architecture/data-contracts.md#americano-11) and [browser isolation notes](../docs/security/security-boundaries.md#chromium-checks).

## Test a two-page journey

Start the same fixture with `node fixtures/browser/serve.mjs clean` at the repository root. From the engine directory run the preview. If you approve the displayed link, actions and assertions, use its reviewed SHA-256 in the next command.

```sh
./bin/brewqa plan --root .. --plan packages/contracts/examples/americano-journey.v1.2.json
./bin/brewqa test --root .. --plan packages/contracts/examples/americano-journey.v1.2.json --target http://127.0.0.1:4173 --approve REVIEWED_SHA256 --profile americano --browser chrome
```

The browser opens the menu, follows the approved link to options, chooses decaf, checks the selected value, clicks the milk checkbox and verifies the state and resulting text. The [1.2 contract](../docs/architecture/data-contracts.md#americano-12) keeps redirects, unrelated requests, form submission and login outside this scope. Use [MCP](../docs/integrations/mcp.md) to expose these checks to an assistant.

## Check a rendered workflow

Follow the [coffee order walkthrough](../docs/testing/rendered-workflows.md) with the [1.7 plan](../packages/contracts/examples/americano-workflow.v1.7.json). Start and end each audited task with `expectText`. Choose an `errorTestId` that should stay hidden or absent. The preview lists the expected steps and marker. The buggy shop returns 200 yet fails at step 7 with `SCREEN_ERROR`. The same order at the fixed shop confirms all four visible results.

## Record and replay a visit

Try the [step-by-step recording guide](../docs/testing/record-replay.md) with the [1.8 menu](../packages/contracts/examples/americano-recording.v1.8.json). Preview with `plan`. Approve that menu for `record --save` and enter `2`, `1` and `0` on separate lines. Review the saved order with `plan --recording ID`. To run `replay`, use that ID, the original browser and the full replay fingerprint. Saving the replay also enables a linked `retest` with `--recording ID`.

Interactive recording has three minutes. Automated replay uses the task timeout. In `--json` mode the recorder reads the same single numbers from standard input without prompts. Only a finished visit returns `recordingId`. The offline review returns `replay.actions` and `replay.sha256`. The [local regression profiles](../projects/README.md#recording-checks) demonstrate how to check the exact approved order before running it.

## Test a local application

Follow the [eight-step menu example](../docs/testing/app-checks.md) to verify a build, start the app, test login and a protected API, then sign out. Version 1.3 uses `--profile americano`. Add `--browser` only for plans with browser tasks. Approve the exact actions with `--allow-build`, `--allow-start`, `--allow-auth` and `--allow-write` as applicable. The first two also require `--node` with the absolute path of a trusted Node executable. Use the [application plan](../packages/contracts/examples/americano-app.v1.3.json) as a reference.

## Inspect a form

Use [the field discovery guide](../docs/testing/form-discovery.md) to try `--forms` in `test` or `retest`. Version 1.4 audits list fields on the last inspected screen. A [version 1.5 form visit](../docs/testing/form-journeys.md) also tracks visible changes after each approved step. Request `--suggest` for invented examples and questions. A selected local `submit` step requires `--allow-submit` each time. These inventories stay out of saved reports. The [local project checks](../projects/README.md) exercise both versions.

For [business rules](../docs/testing/business-rules.md), a 1.6 form visit labels each example and compares the last approved field check, text or value. For example, a group of three should trigger the even-number rule. Look for `Expected` and `Observed` in terminal output and `rule` on the JSON result. The same optional form history and submission permissions apply.

## Capture and compare screenshots

[Run the receipt example](../docs/testing/visual-checks.md) to check a fixed viewport, review local screenshots, compare a pinned reference and retest a visual change. Version 1.4 supports six automatic page checks with `audit: true`. PNG evidence requires both `--allow-screenshots` and `--save`. Use synthetic pages only.

Use `brewqa draft --root DIR --target ORIGIN` to print a proposed plan for discovered static pages. Select a workspace member with `--package`, narrow the scope with repeated `--path` and propose checks with `--audit` and `--capture`. Review the output and save the plan separately. Drafting sends no requests and grants no permission.

## Save a run and retest a fix

For a running local page or browser example, use a [private retest review](../docs/testing/project-connection.md#retest-a-saved-check). From `engine`, replace `RUN_ID` with a saved two-page run ID. The review includes `home` because the selected `missing-page` check needs it. Choose **Save a local report** to compare results.

```sh
./bin/brewqa connect --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000 --run RUN_ID --only missing-page
```

Supply `--run` once and at least one `--only`. Keep the original browser for a browser plan. The private page lists the checks in execution order. The runner rechecks the earlier summary, selected IDs and original expectations after approval. A changed plan needs a new full run.

Both `test` and `retest` print results without saving by default. Add `--save` to authorize local evidence under the supplied root. Use the same reviewed example and authorized server as above.

```sh
./bin/brewqa test --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000 --approve REVIEWED_SHA256 --save
```

Copy the printed run ID (`report.runId` in JSON). Open `.brewqa/runs/RUN_ID/report.html` under the project root to inspect the statuses and reasons offline. After fixing the app, confirm the same plan and server are still authorized. Replace both placeholders below.

```sh
./bin/brewqa retest --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000 --approve REVIEWED_SHA256 --run RUN_ID --only missing-page --save
```

This reruns `home` before `missing-page` because the second check depends on the first. Use `--only home` to run just the first check. Repeat `--only` for multiple distinct IDs. Each prerequisite runs once in the original order. A failed prerequisite still blocks its dependents.

- The verdict and exit code cover only the checks shown, including prerequisites. Compare the number of results with `report.totalTasks`. Run the complete plan again for a full verdict.
- Each saved retest gets a new ID. Its `retestOf` points to the source run. When retesting a retest, select only IDs present in that run. Omit `--save` to display the retest without retaining it.
- The original file can move within the approved root. Preserve its contents, including the target, timeouts, dependency order and assertions. A changed plan requires a new preview, approval and `test`, even if you already approved the new digest.
- Exit 2 includes unreadable or incomplete records (`RUN_UNREADABLE`), scope changes (`RUN_PLAN_MISMATCH`), invalid selections (`INVALID_RETEST_SELECTION`) and storage failures (`RUN_WRITE_FAILED`). A write failure during execution stops further requests. Inspect any completed events before retrying.

### Local evidence and retention

Each saved run has a private directory with a random 32-character lowercase hexadecimal ID. It contains `events.jsonl` with ordered task results, a self-contained HTML report and a versioned `summary.json`. The summary is published last. A hard stop can leave partial files and a log of completed tasks. Only a complete summary is eligible for retesting. A handled cancellation records incomplete checks and keeps earlier results.

Structured records omit request URLs, local paths, headers and bodies. Opt-in screenshots can contain sensitive visible content. They retain plan and task IDs, so choose non-sensitive identifiers. Keep `.brewqa/` ignored in your own project, restrict access to the project directory and review artifacts before sharing them. Nothing is uploaded or automatically deleted. Remove individual run directories when you no longer need their evidence or retests. The [record format](../docs/architecture/data-contracts.md#local-run-records) explains integrity limits.

## Verify

Set `BREWQA_TEST_BROWSER=chrome` to opt into live browser tests locally. In PowerShell use `$env:BREWQA_TEST_BROWSER = 'chrome'`. Without this variable, local Go tests skip the live browser cases. GitHub Actions enables them on both OS runners through `pnpm check:go`. The live suite runs Go packages sequentially to avoid simultaneous browser launches. It covers interactions, redirect blocking, screenshot comparison, page findings and retests.

Run `go vet ./...` and `go test -count=1 -v ./...` here. The HTTP tests start disposable loopback listeners. From the repository root, `pnpm check:go` also checks formatting, builds a temporary native binary and verifies discovery against the web preview and checks the offline plan preview.
