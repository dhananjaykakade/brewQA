# Local MCP tools

Run `brewqa mcp --root DIR` as a child process. The [assistant setup guide](../../plugins/README.md) generates configurations for four clients. The server opens the root once. A tool cannot switch roots, change launch flags or supply a shell command. Reviewed app startup requires a separate operator grant. The MCP server communicates only over stdio.

The Go standard library implements the [stdio lifecycle](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle), [tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) and [prompts](https://modelcontextprotocol.io/specification/2025-11-25/server/prompts) subset. The Go SDK was unavailable for offline verification. This implementation keeps a single module with no new dependencies. Revisit the official SDK before adding more transports or capabilities.

Send newline-delimited JSON-RPC 2.0, one message per line. Initialize and send `notifications/initialized` before calling tools. The tools server negotiates 2025-11-25, 2025-06-18, 2025-03-26 or 2024-11-05. Only protocol responses go to stdout. Requests and encoded result data are bounded at 128 KiB each. Duplicate keys, unknown tool arguments and malformed input are rejected. Operational errors use `isError`. A failed assertion is a test result.

| Tool            | Arguments and result                                                                                                                            |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| brewqa_doctor   | No arguments. Reports local capabilities, execution and save permissions, browser grant.                                                        |
| brewqa_discover | No arguments. Inspects the pinned workspace with a ten-second deadline.                                                                         |
| brewqa_draft    | `target`, optional `package` and `checks`. Validates a host-generated page plan against discovery without executing or saving it.               |
| brewqa_plan     | Relative `file`. Returns the reviewed document, expected outcomes, order and SHA-256. This can include synthetic input.                         |
| brewqa_run      | `file`, `target`, `approve`, `profile` and the permitted `browser` for Americano. Optional `save` defaults to false. Returns a session `jobId`. |
| brewqa_status   | `jobId`. Poll for completion, completed count, verdict and saved run ID. A start acknowledgement does not mean approval or success.             |
| brewqa_cancel   | `jobId`. Requests cancellation. Poll for shutdown and check the resulting verdict.                                                              |
| brewqa_report   | `jobId`. Read a finished redacted report with at most sixteen results.                                                                          |
| brewqa_failures | `jobId`. Read all non-passing results, including blocked checks.                                                                                |
| brewqa_retest   | Run arguments plus the prior saved `runId` and a nonempty `only` array of task IDs. Returns a new job ID.                                       |

## Drafting a plan

Hosts supporting prompts can request `brewqa_generate_plan` with `target` and `goal`. The host assistant interprets the testing goal, uses discovery, then calls `brewqa_draft`. Hosts without prompts can use the tool directly. Each proposed check requires a static page path and expected status. Optional fields are `steps`, `assets`, `audit: true`, `capture: true`, `ruleCase` and `errorTestId` within their respective plan versions. The server validates the resulting plan and returns it for review. Save only the `plan` member with separate authorization. Never execute from a draft alone. See [examples and limits](../testing/visual-checks.md#generate-a-plan-with-an-assistant).

## Execution grants

By default the session cannot run checks. The operator can pin `--target ORIGIN --approve SHA256` when launching the server. Browser runs also require `--browser chrome`, `chromium` or `edge`. Evidence writes need both `--allow-save` at startup and `save: true` on that call. Giving a digest to a tool alone never enables execution. Use a disposable local test service and synthetic data. The host may transmit tool results to its model provider.

The shared [plan engine](../../engine/internal/plan/run.go) validates a fresh file under the pinned root for every job. It enforces origin, hash, profile, browser, dependencies and original retest scope. One job runs at a time with a 30-second budget for 1.0 through 1.2 or a 210-second budget for 1.3 through 1.6. The last eight jobs remain in memory until the process exits. Use the saved run ID for retesting across sessions. End of input cancels the active job and waits for cleanup. An interrupted client should reconnect and inspect saved evidence before assuming completion.

[Application plans](../testing/app-checks.md) use profile `americano`. The operator must enable each required action at launch. The client must also opt in on each `brewqa_run` or `brewqa_retest` call.

| Launch flag           | Boolean tool argument | Scope                                                                                           |
| --------------------- | --------------------- | ----------------------------------------------------------------------------------------------- |
| `--allow-screenshots` | `screenshots`         | Save local PNGs for reviewed visual tasks. Requires a pinned browser and both save permissions. |
| `--allow-submit`      | `submit`              | Rehearse the form's local submit event. Requires a pinned browser.                              |
| `--allow-build`       | `build`               | Run the approved build entry                                                                    |
| `--allow-start`       | `start`               | Run and manage the approved local service                                                       |
| `--allow-auth`        | `auth`                | Use a disposable login and its session                                                          |
| `--allow-write`       | `write`               | Send reviewed non-GET API requests                                                              |

For [guided form visits](../testing/form-journeys.md), include `audit: true` on every proposed page and end each task with an assertion. Without a `ruleCase` or `errorTestId`, actions such as `expectRequired` or `expectValidity` select version 1.5. For example, verify an email is required after choosing delivery. The operator must grant any `submit` step at launch and the host must send `submit: true` for each affected run or retest. The grant allows a local event only. The CLI’s `--suggest` and `--forms` output is unavailable to MCP.

For [rule examples](../testing/business-rules.md), use the owner’s cases and expected results. Give every proposed check `audit: true` and a `ruleCase` of `valid`, `invalid` or `boundary`. Finish each task with `expectValidity`, `expectText` or `expectValue`. For example, if the owner says three guests should fail the even-number rule, use `ruleCase: "invalid"` and check `stepMismatch`. The draft selects 1.6. A saved plan still requires review and all existing grants. Reports include the fixed `rule` labels without the page text.

For [rendered workflows](../testing/rendered-workflows.md), confirm a positive result and the error marker with the owner. Propose `audit: true` and `errorTestId` on every visit. Start and end each with `expectText`. For example, a visible order error stops a coffee check even if the drink summary is correct. The draft selects 1.7. Keep rule cases and captures in separate plans. Review the local draft before granting any run. Read `workflow.checkpoints`, `workflow.matched` and any `failedStep` together. HTTP 200 alone cannot prove the workflow passed.

[Recording menus](../testing/record-replay.md) use the local CLI only. MCP cannot choose actions, grant recording access or approve a replay. Keep the menu and recording local. A 1.8 menu cannot run as an ordinary `brewqa_run` request.

Build and start grants require `--node ABSOLUTE_PATH` on the server. Use `--browser` only if the plan includes browser tasks. The doctor reports enabled actions. An agent cannot choose an executable, supply credentials or grant itself permission. Configure the disposable identity in the operator-controlled server environment only. Remove grants after use.
