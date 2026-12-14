# BrewQA development CLI

Use Go 1.26.12 or a newer patched release. Run `go version` inside this directory before building. The module recommends Go 1.26.12 for the HTTP standard library fixes. On an offline machine, preinstall that toolchain. Rebuild any earlier development binary to pick up the fixes.

Build once to preserve the native exit code when scripting.

```sh
go build -trimpath -o ./bin/brewqa ./cmd/brewqa
./bin/brewqa --version
./bin/brewqa doctor --root ../apps/web --json
./bin/brewqa discover --root ../apps/web --json
```

On Windows use [the PowerShell instructions](../INSTRUCTIONS.md). Omit `--json` for readable text. The JSON envelope has `version`, `command` and one of `capabilities`, `project`, `result`, `review`, `report` or `error`. These development records may change.

## Inspect a project

- `doctor` verifies that the project directory opens and looks for Node, npm, pnpm, Git and a Chromium-family executable. Missing tools appear as capability flags or warnings. It never launches those programs or verifies their versions.
- `discover` reads one package. Pass the app directory for a monorepo. The default root is the current directory. Script names are filtered and sorted. Script bodies stay out of output. No project code runs.
- Next.js discovery reads App Router and Pages Router filenames, including route groups and dynamic segments. It labels candidate pages and API handlers. File names cannot establish supported HTTP methods, rewrites, middleware behavior or reachable URLs. Parallel and intercepted segments are skipped.
- React and Vite projects with an `index.html` yield a possible home page. Other Node packages report limited coverage. Gaps and untested candidates are distinct from passing checks. Review names before sharing output.

Discovery uses Go's rooted file access. The manifest must be a regular file up to 1 MiB. Traversal has a budget of 5,000 entries, 32 nested directories and a cooperative ten-second deadline. An exceeded limit ends inspection with an error. No dependencies are installed.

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

A required failure takes precedence over incomplete evidence, then optional gaps. The verdict applies only to the approved assertions. Browser automation and MCP are planned.

## Save a run and retest a fix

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

Artifacts omit request URLs, local paths, headers and bodies. They retain plan and task IDs, so choose non-sensitive identifiers. Keep `.brewqa/` ignored in your own project, restrict access to the project directory and review artifacts before sharing them. Nothing is uploaded or automatically deleted. Remove individual run directories when you no longer need their evidence or retests. The [record format](../docs/architecture/data-contracts.md#local-run-records) explains integrity limits.

## Verify

Run `go vet ./...` and `go test -count=1 -v ./...` here. The HTTP tests start disposable loopback listeners. From the repository root, `pnpm check:go` also checks formatting, builds a temporary native binary and verifies discovery against the web preview and checks the offline plan preview.
