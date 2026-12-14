# BrewQA development CLI

Use Go 1.26.12 or a newer patched release. Run `go version` inside this directory before building. The module recommends Go 1.26.12 for the HTTP standard library fixes. On an offline machine, preinstall that toolchain. Rebuild any earlier development binary to pick up the fixes.

Build once to preserve the native exit code when scripting.

```sh
go build -trimpath -o ./bin/brewqa ./cmd/brewqa
./bin/brewqa --version
./bin/brewqa doctor --root ../apps/web --json
./bin/brewqa discover --root ../apps/web --json
```

On Windows use [the PowerShell instructions](../INSTRUCTIONS.md). Omit `--json` for readable text. The JSON envelope has `version`, `command` and one of `capabilities`, `project`, `result` or `error`. These development records may change.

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

An HTTP status alone cannot establish application readiness. The CLI does not load the [shared example](../packages/contracts/examples/espresso-http.v1.json) as a plan. The interoperability test checks its field values and types. MCP, browser automation, scheduling, persistent evidence and readiness verdicts are planned.

## Verify

Run `go vet ./...` and `go test -count=1 -v ./...` here. The HTTP tests start disposable loopback listeners. From the repository root, `pnpm check:go` also checks formatting, builds a temporary native binary and verifies discovery against the web preview.
