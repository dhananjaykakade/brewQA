# Changelog

## Unreleased

- [Compare QA checks](docs/testing/qa-adapters.md) on a sample receipt and saved dependency reports. The opt-in `benchmark:adapters` command shows the time each check took and the changes it missed.

- [Check a fix](docs/testing/project-connection.md#retest-a-saved-check) against the original plan. Compare two linked summaries in the report viewer, see which earlier problems still need a retest and review the selected checks with `brewqa connect --run` and `--only`.

- [Connect a project](docs/testing/project-connection.md) with `brewqa connect`. Review the actual folder, address and steps on this computer. Cancel or grant specific permissions for one local page or browser run.

- Choose a check in the [testing dashboard](apps/web/README.md#testing-dashboard), compare sample results from Get Invoice and Evolve AI and copy a checklist for your team. The guides explain which steps need permission on the test computer.

- Allow Windows browser helpers to release temporary files during the remaining shutdown time. A persistent cleanup failure has its own reason code and [follow-up instructions](docs/testing/production-readiness.md#read-the-decision).

- Combine selected saved runs and local security checks in an [offline release review](docs/testing/production-readiness.md). `brewqa readiness` explains blockers, missing evidence and remaining manual checks. A partial retest cannot silently replace a full plan.

- Show [security evidence coverage](docs/testing/security-review.md#how-much-did-we-check) in both local reviews. Count each category once and keep warnings visible alongside missing evidence.

- Match pnpm lockfiles to [offline OSV reports](docs/testing/security-review.md#check-a-pnpm-lockfile-offline). Both review commands now accept the redacted summary and support `--access admin` for administrator-only checks. Existing owner checks remain the default.

- [Record and replay a local visit](docs/testing/record-replay.md) with an Americano 1.8 menu. Choose actions by number, review their order without field values and approve replay separately. A changed control stops the run before use. The local project checks cover Get Invoice and Evolve AI.

- Check [visible workflow results](docs/testing/rendered-workflows.md) with Americano 1.7. A marked error can fail a page returning HTTP 200. The terminal and both report viewers show progress, including the last failed step. Local exercises cover a changing invoice total and the Evolve AI exam screens.

- Review [selected security evidence](docs/testing/security-review.md) offline with `brewqa security`. The CLI flags possible credential exposure, summarizes dependency evidence and compares isolated database, access and rate-limit observations. Text and JSON explain how to investigate and repeat each check.

- Compare valid, invalid and boundary examples with [Americano 1.6 rule checks](docs/testing/business-rules.md). The CLI, offline report and local viewer show the expected result and what happened. New [project checks](projects/README.md) cover invoice discounts and student name length.

- Suggest invented answers with reasons, ask before uncertain choices and track conditional fields with [guided form checks](docs/testing/form-journeys.md). Version 1.5 can rehearse the local submit handler with a separate grant. [Local project examples](projects/README.md) exercise Get Invoice’s optional sections and Evolve AI’s student validation.

- Add plain-language source comments, [worked examples](docs/code-guide.md) and [third-party sources](docs/engineering/third-party-sources.md). The [menu example](docs/testing/app-checks.md) has new script fingerprints because comments change the approved bytes. Review it again before a fresh run.

- List visible form fields during [approved CLI audits](docs/testing/form-discovery.md), accept router history initialization at the exact reviewed URL and add [opt-in local regression checks](projects/README.md) with known failure cases.

- Try an expected 404 in the [web examples](apps/web/app/examples/page.tsx) and copy a matching Node.js test. Add a [private package walkthrough](apps/web/app/packages/page.tsx), [contributor guidance](CONTRIBUTING.md) and a [code of conduct](CODE_OF_CONDUCT.md).

- Add [`@brewqa/test`](packages/npm/TESTING.md) as a private, offline dev dependency. Await checks for local HTTP responses, approved plans and targeted retests from JavaScript or TypeScript. Include the CLI and all six native targets in a single archive.

- Guide visitors through the greeting demo, a receipt screenshot comparison and local setup. Explain report results, page issues and retest coverage. Accept the field order written by the Go runner for saved retests.

- Build [private native packages and an npm launcher](packages/npm/README.md) for Windows, Linux and macOS on x64 and arm64. Verify exact versions, executable hashes and offline installation. Route termination and hangup signals through CLI cancellation.

- Add [assistant compatibility checks](docs/integrations/host-compatibility.md) for Claude Code, Gemini CLI and Cursor project settings in the Grok Build terminal. Reject duplicate configuration options and verify read-only and approved runs for each local launch configuration.

- Add [local benchmarks](benchmarks/README.md) for native startup, discovery, HTTP checks and report publication. Optionally measure a Chromium interaction with separate CPU and memory samples for the runner, browser and helpers.

- Add [Americano 1.4 visual checks](docs/testing/visual-checks.md), local PNG comparison and six automatic page diagnostics. Add the `brewqa_generate_plan` MCP prompt, `brewqa_draft` tool and offline `draft` command.

- Add [Americano 1.3](docs/testing/app-checks.md) for reviewed Node builds and startup, cookie login and logout, JSON API assertions, per-action MCP permissions and local reports with build exit codes.

- Discover packages from declared workspaces and literal route candidates from React, Vite and Node source without running it.
- Add Americano 1.2 for scoped links, single-select controls and visible, value and checked assertions. Existing plans retain their hashes.
- Add nine local MCP tools, a Codex plugin, a disposable Codex integration check and configuration generation for Claude Code, Cursor and Gemini CLI.

- Add a Next.js quickstart, an interactive browser-check replay and a local viewer for version 1 run summaries. Configure the web workspace for Vercel.

- Run approved Americano 1.1 interactions in local Chromium. Fill text, click controls, verify visible text and retest with the same plan and browser.

- Add opt-in local JSON, event and HTML reports with `test --save`. Use `retest --run ID --only TASK` to repeat approved assertions and their prerequisites.

- Preview Espresso plans offline with `plan` and require an exact origin and reviewed digest for `test`.
- Add bounded HTTP dependencies, task results, verdicts and a second shared contract example.

- Pin Go 1.26.12 for the CLI and CI to include the standard library HTTP security fixes.

- Add native `doctor` and `discover` commands with text and JSON output.
- Add a single loopback GET status check with timeouts, redirect isolation and distinct exit codes.

- Set up the repository structure, contribution rules, local hooks and CI configuration.
- Add a draft Espresso HTTP contract, a shared example, validation tests and a Go compatibility test.
- Add the static Next.js example page, architecture decisions and engineering backlog.

No BrewQA release, npm publication or hosted testing service is available.
