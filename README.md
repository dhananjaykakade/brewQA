# BrewQA

**You vibe. We verify.**

BrewQA is a local-first testing toolkit in development. An AI assistant can propose checks for a web app. A Go runner in the authorized workspace verifies approved checks and can retain local evidence. The design requires no BrewQA account, paid model API or hosted browser.

**Current stage** The native CLI inspects web projects and workspace packages and runs reviewed Espresso HTTP plans against one loopback test server. A plan can check up to 16 routes in dependency order. [Americano application plans](docs/testing/app-checks.md) verify Node builds, start local apps, test cookie login and logout, and check protected JSON APIs. The [Next.js site](apps/web/README.md) includes a replayable greeting test, CLI documentation and a local report viewer. The [Chromium runner](engine/README.md#test-a-chromium-interaction) can fill fields, follow reviewed links, select options and verify text and control state. The [local MCP server](docs/integrations/mcp.md) shares the same test engine. [Private native builds and an npm launcher](packages/npm/README.md) are available for local testing. Nothing has been published.

**New to testing?** [Follow one check from start to finish](docs/code-guide.md). See why a greeting fails, how to check a changing form and which files explain each result. The [source guide](docs/engineering/third-party-sources.md) lists the libraries, design elements and development tools used by BrewQA.

## Add a check to a JavaScript project

Build the private [`@brewqa/test` dev dependency](packages/npm/TESTING.md) with `pnpm package:native`. Install the resulting `brewqa-test-0.1.0-dev.tgz` from disk. You can use Node's test runner, Vitest or Jest. A test against a site you already run locally can be as small as this.

```js
import { test } from 'node:test';
import { expectStatus } from '@brewqa/test';

test('home page opens', async () => {
  await expectStatus({ target: 'http://127.0.0.1:3000' });
});
```

Use `expectPlan` to check a reviewed plan and `expectRetest` to repeat selected checks with their prerequisites. The [package guide](packages/npm/README.md) explains how to verify the build and choose the smaller CLI-only install.

## Review security evidence

Try the [offline receipt example](docs/testing/security-review.md) to see who could open a private record, when a request was blocked and how to follow up on a warning. `brewqa security` reads only the files you name. It can check source and browser files for possible credentials, count declared dependencies and explain an existing npm advisory report. A checked example leaves production readiness open.

## Review a release

Run `brewqa readiness --root .` for a starting checklist. The [release walkthrough](docs/testing/production-readiness.md) shows how to combine saved test runs and security evidence. You can see blockers, missing checks and what the release owner still needs to verify, even after the test servers have stopped.

## Check a form

[Try the field inventory](docs/testing/form-discovery.md) on a local example. Add `--forms` to an approved browser audit to list visible controls, required fields and missing labels without printing their values. See the [real-project checks](projects/README.md) for repeatable Get Invoice, Evolve AI and private form examples.

[Try a changing form](docs/testing/form-journeys.md) with the coffee tasting example. Ask for invented answers with `--suggest`, choose a delivery method and check what happens when the visitor goes Back. Rehearsing the local Submit event requires separate permission.

Check [validation and business rules](docs/testing/business-rules.md) with a group of 4, a rejected group of 3 and both size limits. The local report explains what you expected and what the app showed without recording the answers.

## Check what someone sees

[Try a coffee order that fails with HTTP 200](docs/testing/rendered-workflows.md). Follow the drink from the menu to the final summary. See why a visible order error stops the check, then retest the fix with the same plan.

[Record your own order and replay it](docs/testing/record-replay.md). Choose milk before decaf, check the recorded steps and try again after the shop changes the checkbox label.

## Check a page visually

[Capture a receipt and reproduce a visual regression](docs/testing/visual-checks.md) with an approved local browser. Compare a pinned reference, inspect changed pixels and check for six common image, layout and labeling problems. Images stay in the run directory. Ask your existing assistant to draft page checks with `brewqa_draft`, or use `brewqa draft` for an offline starting point.

Try the [keyboard and receipt examples](docs/testing/qa-adapters.md) to see which checks catch a changed color, a wrong order status or a button that Tab skips.

## Use an assistant

[Generate a Codex plugin or settings for Claude Code, Cursor and Gemini CLI](plugins/README.md). Start with read-only discovery. Enable execution only for an operator-reviewed local plan. See [host compatibility](docs/integrations/host-compatibility.md) for tested versions, repeatable connection checks and the limits of Cursor desktop and Codex Cloud coverage.

## Start here

Use Git, Node.js 24 (or 22.13 and later in the 22.x line), pnpm 10.15.1 and Go 1.26.12 or a newer patched release. Start from a work branch. Review [the hooks](docs/development/development-workflow.md) before installing.

```sh
pnpm install --frozen-lockfile
pnpm verify
pnpm dev
```

Open [the local preview](http://127.0.0.1:3000). On the [testing dashboard](http://127.0.0.1:3000/dashboard), compare a 10% invoice discount with one over the limit. Copy a checklist for your team, follow [the quickstart](http://127.0.0.1:3000/docs) or view a [saved summary](http://127.0.0.1:3000/reports). The site never executes a plan or uploads reports.

Choose **Connect a project** to [practice a private review](docs/testing/project-connection.md). The local runner shows the selected folder, test address, steps and requested access. Cancel or approve one run on the test computer.

In [Reports](http://127.0.0.1:3000/reports), choose **Try a failed order**, then **See the fix**. The café confirms three of four results before the repair and all four afterward. To check your own fix, [repeat a saved check](docs/testing/project-connection.md#retest-a-saved-check) and compare both summaries on this device.

Try [a page check](http://127.0.0.1:3000/examples) with a saved response. Choose a missing page and see when a 404 passes. The [package walkthrough](http://127.0.0.1:3000/packages) shows how to verify the private archive, install it offline and run the same test on your computer.

## Try the CLI

With the preview running, open a second terminal at the repository root. Only target a local test app you control.

```sh
cd engine
go run ./cmd/brewqa doctor --json
go run ./cmd/brewqa discover --root ../apps/web --json
go run ./cmd/brewqa espresso --target http://127.0.0.1:3000 --path / --expect 200 --json
```

A matching response produces `PASS`. An unexpected status produces `FAIL`. Discovery lists candidates without requesting any of them. See the [CLI guide](engine/README.md) for limits and native exit codes.

## Review a plan before running it

From `engine`, preview the two checks for the local example site. This step reads the file without opening a connection.

```sh
go run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json
```

Check the target, paths, expected statuses and timeouts. If you control the test server and approve both checks, use the printed SHA-256 in the [run instructions](engine/README.md#review-and-run-an-espresso-plan). A change to an assertion invalidates the previous approval.

Add `--save` to keep an offline HTML report, JSON summary and event log. After fixing the app, [retest selected checks](engine/README.md#save-a-run-and-retest-a-fix) and their prerequisites against the same approved plan. Each saved retest links to the previous run.

## Try a browser interaction

Run `node fixtures/browser/serve.mjs buggy` from this checkout. The [Americano walkthrough](engine/README.md#test-a-chromium-interaction) shows how to review the synthetic greeting flow, see the seeded failure, and retest the fix in a fresh headless browser.

## Explore the project

| Area                                                 | What you can inspect                                          |
| ---------------------------------------------------- | ------------------------------------------------------------- |
| [Shared contracts](packages/contracts/README.md)     | Versioned HTTP, browser and app plans, tests and JSON Schemas |
| [Engine](engine/README.md)                           | Go CLI, local discovery, browser, API and application checks  |
| [Benchmarks](benchmarks/README.md)                   | CLI, HTTP and Chromium timings, CPU and memory samples        |
| [Web](apps/web/README.md)                            | Next.js site, documentation, report viewer and Vercel setup   |
| [Architecture](docs/architecture/system-overview.md) | Execution boundaries and the architecture decisions           |
| [Backlog](TODO.md)                                   | Deliverables and acceptance criteria from P0 to P5            |

See [Windows setup](INSTRUCTIONS.md), [contributing](CONTRIBUTING.md), the [code of conduct](CODE_OF_CONDUCT.md), [security reporting](SECURITY.md) and the [change log](CHANGELOG.md).

## License

The project owner has deferred the license decision. No open-source license has been granted for BrewQA yet. Dependencies retain their respective licenses.
