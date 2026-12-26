# @brewqa/test

Write a local HTTP check or run a reviewed BrewQA plan from a JavaScript or TypeScript test. Each assertion returns a promise. Await it so the test runner sees failures. Importing the package starts no processes.

## Install for development

Use Node 24 or Node 22.13+ in the 22.x line. Copy a trusted `brewqa-test-0.1.0-dev.tgz` to your project's `vendor/` directory and verify its SHA-256 against the build's trusted `SHA256SUMS`. This private preview is installed from disk.

```sh
npm install --save-dev --offline --ignore-scripts --no-audit --no-fund ./vendor/brewqa-test-0.1.0-dev.tgz
```

Keep the tarball accessible at the same relative path when using the lockfile with `npm ci`. An existing project's other dependencies must also be cached for offline installs. The package includes the `brewqa` CLI, TypeScript declarations and the Windows, Linux and macOS binaries for x64 and arm64. It has no runtime dependencies, install scripts, browser downloads or Go toolchain requirement. Install only one package providing the `brewqa` command in a project.

## Check a local page

Start your own test site at the address below. Save this as `site.test.mjs`, adjusting the origin and expected routes for your fixture.

```js
import { test } from 'node:test';
import { expectStatus } from '@brewqa/test';

const target = 'http://127.0.0.1:3000';

test('home opens', async () => {
  await expectStatus({ target });
});

test('missing page returns 404', async () => {
  await expectStatus({ target, path: '/missing', expectedStatus: 404 });
});
```

Run `node --test site.test.mjs`. In a project using Vitest, Jest or Playwright Test, import `test` from your runner and use the same awaited assertions in the Node environment. Run this code outside the browser page. CommonJS callers can use `require('@brewqa/test')` on supported Node versions with synchronous ESM loading.

Each call sends one GET with a five-second request deadline. The default path is `/` and the expected status defaults to 200. Use a loopback HTTP origin with an explicit port and a literal path. The checker never follows a redirect. An expected 302 checks the redirect response itself.

## Run a reviewed plan

For a site running locally, create `smoke.json` in your project root.

```json
{
  "schemaVersion": "1.0",
  "planId": "smoke",
  "profile": "espresso",
  "target": "http://127.0.0.1:3000",
  "tasks": [
    {
      "id": "home",
      "kind": "http",
      "method": "GET",
      "path": "/",
      "expect": { "status": 200 },
      "timeoutMs": 5000,
      "dependsOn": [],
      "required": true
    }
  ]
}
```

Preview with the installed command. On Windows use `.\\node_modules\\.bin\\brewqa.cmd plan --root . --plan smoke.json`. On Linux or macOS use `./node_modules/.bin/brewqa plan --root . --plan smoke.json`. Check every action, path, assertion and the exact origin. Copy the printed SHA-256 into your test only after that review. Never derive approval from the same file automatically at run time.

```js
import { test } from 'node:test';
import { expectPlan } from '@brewqa/test';

test('reviewed smoke checks', async () => {
  const report = await expectPlan({
    root: process.cwd(),
    plan: 'smoke.json',
    target: 'http://127.0.0.1:3000',
    approve: 'REPLACE_WITH_REVIEWED_SHA256',
  });
  console.log(report.verdict);
});
```

- Only a passing verdict resolves. A mismatch, a blocked or incomplete run, and a verdict requiring review all reject. A `BrewQAError` has a stable `code` and may include the redacted `result` or `report`. A changed plan needs fresh review.
- Add `save: true` to write local evidence under `.brewqa/runs/`. Use `expectRetest({ ...options, run: savedRunId, only: ['home'] })` with the same reviewed options to repeat selected checks and their prerequisites.
- For a reviewed browser plan set `profile: 'americano'` and choose `browser: 'chrome'`, `'chromium'` or `'edge'`. Install the browser separately. Screenshots also require `save: true` and `allowScreenshots: true`. Use synthetic data. The JavaScript API grants no build, startup, sign-in or write permissions for app actions.
- For the [1.5 tasting example](../../docs/testing/form-journeys.md), add `allowSubmit: true` to the reviewed browser options only after approving the local event. For example, `await expectPlan({ ...reviewed, profile: 'americano', browser: 'chrome', allowSubmit: true })` requires the reviewed root, plan, target and fingerprint in `reviewed`. A retest that includes the event needs a fresh grant. For field examples or step history, use the CLI.
- For [1.6 rule examples](../../docs/testing/business-rules.md), use the normal reviewed browser options. Each task includes a `rule` with `case`, `expected` and `observed`. For example, `report.results.find((row) => row.id === 'odd-group')?.rule?.observed` returns `stepMismatch` on the practice plan. A failed plan exposes the same details on `error.report`. A `notChecked` label means the comparison could not finish.
- For a [1.7 order workflow](../../docs/testing/rendered-workflows.md), use the reviewed browser options with `save: true`. The broken example throws a `BrewQAError` with code `SCREEN_ERROR`. Read `error.report?.results[0]?.workflow` for `{ checkpoints: [1, 3, 5, 7], matched: 3 }`. After fixing the shop, call `expectRetest` with the same options, the saved `run` ID and `only: ['customize']`. The new result should confirm four text checks.
- All three assertions accept an optional `signal` for cancellation. Allow time for the runner's own deadlines and browser shutdown. A caller timeout alone may leave work running. Windows can terminate a child immediately on abort.

For a [1.8 recording menu](../../docs/testing/record-replay.md), use the local CLI. The test helpers do not start interactive recording or grant replay approval.

## Understand a failure

| Code or verdict            | What to do                                                                                                                                                            |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `STATUS_MISMATCH`          | Compare the expected and actual status. Inspect your local app logs for the route you tested.                                                                         |
| `TARGET_DENIED`            | Use HTTP on `127.0.0.1`, `localhost` or `[::1]` with an explicit port. Put the route in `path`, without a query or fragment.                                          |
| `APPROVAL_MISMATCH`        | Check the exact origin against the plan. Preview again and review all edits before updating the approved hash.                                                        |
| `ACTION_APPROVAL_REQUIRED` | Check whether the plan asks for a local Submit event, screenshots or app actions outside this API. Use the CLI to review and approve additional actions individually. |
| `INCOMPLETE` or `REVIEW`   | Inspect `error.report.results`. A blocked prerequisite or optional failure needs attention.                                                                           |
| `INSTALLATION_ERROR`       | Verify the archive against its trusted checksum and reinstall. Never edit the embedded hashes.                                                                        |

For a saved failure, find the run ID in `error.report?.runId`. After fixing the app, pass that ID to `expectRetest`. The returned `results` cover only the selected tasks and their prerequisites. Compare their count with `totalTasks` before treating a retest as full coverage.
