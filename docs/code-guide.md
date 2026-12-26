# Follow a BrewQA check from start to finish

Suppose someone says, “The greeting works.” Try a more precise question. **When Sam presses Say hello, does the page say “Hello, Sam!”?** You can understand the test by following those three details through the project.

## See the difference without installing anything

In the BrewQA website demo, choose **Run demo**. The sample uses “Hello, stranger!” on purpose. Typing the name and pressing the button both work. The third step fails because the text is wrong. Choose **Apply fix and retest** to see the same expectation pass. This exercise changes only the example on the page.

To follow the code, open [the demo](../apps/web/app/components/demo.tsx) and search for `play`. The explanation above it describes the button. The first few comments point to the name and greeting in the [actual example plan](../packages/contracts/examples/americano-browser.v1.1.json).

A comment is a note for a reader. Look just above a name for `//` in [Go](https://go.dev/doc/comment) or `/**` in [JavaScript](https://jsdoc.app/about-getting-started) and [TypeScript](https://www.typescriptlang.org/docs/handbook/jsdoc-supported-types.html). An `@see` link points to the library or standard involved. Your editor can also show those notes when you hover over a function such as `expectStatus`.

## Read a real test like a checklist

Open the [greeting plan](../packages/contracts/examples/americano-browser.v1.1.json). It uses JSON, a file format for labeled information. JSON does not support comments, so the explanation lives here.

| Part of the file    | What it means for this check                                                                    |
| ------------------- | ----------------------------------------------------------------------------------------------- |
| `target` and `path` | Use the home page (`/`) of a test server on this computer at port 4173.                         |
| `profile`           | `americano` allows a browser plan. A person must still select the browser and approve the plan. |
| `assets`            | The page needs its local `/greeting.js` script to respond to the button.                        |
| `expect.status`     | The page must open with status 200. That is only the first condition.                           |
| `fill` and `testId` | Find the box marked `name` in the sample and type Sam.                                          |
| `click`             | Press the button marked `greet`.                                                                |
| `expectText`        | Find `result` and compare the displayed words with “Hello, Sam!”.                               |
| `required`          | If this expectation fails, the run is marked `NOT READY`.                                       |
| `timeoutMs`         | Give the task 15,000 milliseconds, or 15 seconds, to finish.                                    |

The same [practice page](../fixtures/browser/index.html) can load the [broken reply](../fixtures/browser/buggy/greeting.js) or the [working reply](../fixtures/browser/clean/greeting.js). The [browser walkthrough](../engine/README.md#test-a-chromium-interaction) runs those versions on your computer. Keep the expected name unchanged when you fix the reply.

### Who can do what?

For a [private connection](testing/project-connection.md), follow the [folder and plan selection](../engine/cmd/brewqa/connect.go), [required permissions](../engine/internal/connection/review.go) and [one-use form](../engine/internal/connection/server.go). For example, the student form needs a separate submission rehearsal. The [command tests](../engine/cmd/brewqa/connect_test.go) show what happens when a person cancels or the file changes.

1. **Find possible pages.** [Discovery](../engine/internal/discovery/discovery.go) reads project files. A page appearing in the list means it was found. It might still be broken.
2. **Suggest checks.** A person or a connected assistant can [draft a plan](../engine/internal/plan/draft.go). The draft is a suggestion. It cannot open the page or submit a form.
3. **Review the details.** [Plan review](../engine/internal/plan/plan.go) checks limits and puts prerequisites in order. A long code called a SHA-256 fingerprint identifies the reviewed instructions. Changing “Sam” to “Alex” changes that code.
4. **Give specific permission.** The [runner](../engine/internal/plan/run.go) checks that the plan, address and approval still match. [Extra permissions](../engine/internal/plan/suite.go) cover actions such as starting an app or saving screenshots. A changed fingerprint means stop and review the change.
5. **Look at the result.** [Browser actions](../engine/internal/browser/actions.go) interact with the reviewed elements. [The result writer](../engine/internal/evidence/store.go) can save a local report when requested. [The viewer](../apps/web/app/reports/viewer.tsx) can open the original summary on your device.

## What if the number of fields changes?

Start with the [two-control practice check](testing/form-discovery.md). The [plan](../fixtures/browser/inspect-options.json) asks for a page audit. Adding `--forms` to the approved local command gives a list like this.

```text
2 visible fields listed, 0 hidden or inactive, 0 omitted. Current screen only.
  Standalone, field 1, selection list
  Standalone, field 2, checkbox
```

The selection list is the coffee blend. The checkbox is milk. “Standalone” means the page has not grouped them inside a form. The [field reader](../engine/internal/browser/forms.go) records the kind of each control and flags such as required. The [terminal output](../engine/cmd/brewqa/plan.go) leaves out names, answers and option text.

Now consider an invoice. What should happen to the first description if someone adds a second item, then removes it?

| What the local example does             | What to look for                                   |
| --------------------------------------- | -------------------------------------------------- |
| Open one sample line                    | 26 visible controls                                |
| Type a description and add another line | 32 visible controls and the same first description |
| Remove that second line                 | 26 visible controls and the same first description |

These counts belong to the [Get Invoice example](../projects/README.md). Your invoice may have different fields. In a second exercise, opening the branding and payment sections revealed eleven controls. Closing both brought the visible count back to 26. Each check starts with a fresh page. The version 1.4 example above describes one screen. Versions 1.5 and 1.6 also track changes within a check.

If choosing “Business” reveals more questions, tell the reviewer what should appear, whether it is required and what should survive Back. [Try the coffee tasting](testing/form-journeys.md) to follow the same idea from an empty email field to a confirmation.

For a [rule you can describe](testing/business-rules.md), give one example that should work, one that should fail and one at the limit. If two letters are enough for a student name, try Sam, J and Jo. The [comparison code](../engine/internal/browser/rules.go) records whether the error matched your expectation. Your examples stay in the local plan.

1. [Propose an answer](../engine/internal/browser/suggestions.go). The browser tries invented values on a separate control. A minimum of two guests rules out one. A list of delivery choices needs your decision.
2. [Follow the same field](../engine/internal/browser/journey.go). A box that moves down the page keeps its number. A new box gets a new number. The typed answer never goes into this history.
3. [Check the result](../engine/internal/browser/actions.go). In the [student exercise](../projects/evolve-student.mjs), fixing the email should clear that error and leave the password error in place. The practice Submit event requires separate permission. No account is created.

- **Missing label** means BrewQA could not find a usable name with its checks. Try to identify the field with a keyboard and ask for a clearer label.
- **Hidden or inactive** means the field was excluded from the visible list. Check it again in the state where it should appear.
- **Omitted** means the visible list exceeded 256 fields. For example, 267 visible fields leave 11 to review separately. A page over the inspection limit can stop the audit entirely.
- **No inventory** can mean a check stopped early. A missing list provides no evidence about the number of fields.

The list appears in local command output only. It does not fill fields, prove that a server validates them, or enumerate every route through a form. A separately approved screenshot can contain other private page content.

## How can a failure be a good result?

Try the [testing dashboard](../apps/web/README.md#testing-dashboard). A 100.01% discount stops an invoice journey. In a test of the limit, the same warning confirms the rule. In [the examples](../apps/web/app/dashboard/checks.ts), compare the last row of `workflows` with `rules`. Each row lists the action, expectation and observation in that order. The [dashboard](../apps/web/app/dashboard/planner.tsx) displays those rows. The `checklist` function turns the chosen steps and expectations into text for a person to review.

On the [examples page](../apps/web/app/examples/page.tsx), choose the missing page. Expecting 200 fails because the recorded reply was 404. Expecting 404 passes when the question is “Does the app correctly report a missing page?” The [example code](../apps/web/app/examples/status.ts) keeps whichever answer you chose.

The [project tests](../projects/run.mjs) go one step further. They deliberately try a wrong expectation and require BrewQA to catch that specific mistake. If a missing label is expected, a browser timeout cannot stand in for the label problem. This explains how a successful test of BrewQA can include a deliberately failed app check.

| Decision               | What to do next                                                                                        |
| ---------------------- | ------------------------------------------------------------------------------------------------------ |
| `PASSED CHECKED SCOPE` | Review what was covered and list the screens or rules still missing.                                   |
| `NOT READY`            | Find the required check that failed. Compare the expected and actual results before changing anything. |
| `INCOMPLETE`           | Resolve the interruption, missing permission or blocked prerequisite, then rerun.                      |
| `REVIEW`               | Inspect optional problems or a plan with no required checks. Decide which outcomes matter.             |

For a saved run, [retesting](../engine/internal/plan/retest.go) repeats the chosen checks and their prerequisites. It needs the same approved plan. The old report remains available for comparison. The [report reader](../apps/web/app/reports/summary.ts) checks for damaged files but cannot prove who created them.

To follow a fix, open the [coffee example](../apps/web/app/reports/coffee.json). The [comparison](../apps/web/app/reports/retest.ts) matches the earlier ID to `retestOf` and checks the recorded expectations. For example, three confirmed messages can become four, but the steps that expect them must stay the same. The [guidance](../apps/web/app/reports/guidance.tsx) keeps earlier problems visible when the new run did not repeat them. The [private review](testing/project-connection.md#retest-a-saved-check) gets its instructions from the local plan.

## How can a page open and still fail?

The [coffee order](testing/rendered-workflows.md) checks the menu, the initial drink, the new blend and the milk choice. The [workflow code](../engine/internal/browser/workflow.go) records those four step numbers. The [browser](../engine/internal/browser/actions.go) checks for the chosen error panel before accepting the text. At the broken shop, the drink name still matches. The warning stops the visit at step 7. The [report reader](../apps/web/app/reports/summary.ts) checks that only the first three results counted.

## How does BrewQA know what to replay?

In the [practice order](testing/record-replay.md), you enter `2` before `1`. The [terminal](../engine/cmd/brewqa/record.go) shows the labels and reads the numbers. The [browser](../engine/internal/browser/record.go) compares each control before acting. For example, “Milk” becoming “Oat milk” changes its fingerprint even if its test ID stays the same.

The [recording file](../engine/internal/evidence/recording.go) holds choice numbers and fingerprints. The [review](../engine/internal/plan/recording.go) gets actions and sample answers from the original approved menu. A recording cannot add a new instruction. The first and last checks stay in place even when you change the order in the middle.

## Where to read next

For a security review, start with [the coverage count](testing/security-review.md#how-much-did-we-check). In [the report code](../engine/internal/security/report.go), `summarize` uses the original file number to group observations. The query, account access and request limit can produce several messages from one controls file. They still count as one category, and a missing observation keeps it open.

For a pnpm workspace, [the importer](../projects/pnpm-audit.mjs) matches each version once and checks the group IDs against the advisories. A missing version stops the import. [The Go reader](../engine/internal/security/dependencies.go) checks the resulting counts and keeps unrated findings visible. Try the [invented blocker](testing/security-review.md#try-a-complete-review-with-a-blocker) to see why a complete checklist can still require a fix.

For [control comparisons](../engine/internal/security/controls.go), the operator selects the policy. For example, a membership check can confirm that a regular user cannot enter an administrator-only operation. It cannot confirm who owns an invoice. The [PostgreSQL helper](../projects/query-evidence.mjs) keeps only counts from observations made by the project's own test.

For a release decision, follow the [readiness walkthrough](testing/production-readiness.md). The [plan reader](../engine/internal/plan/saved.go) checks the saved results against what you asked to test. The [review](../engine/internal/readiness/review.go) keeps a failed order visible alongside a successful retest and lists checks that still need evidence.

| If you want to understand…                           | Start here                                                                                                                                                                                                    |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| How to call a test from your own project             | [Install and run the private test package](../packages/npm/TESTING.md), then read [the editor hints and examples](../packages/npm/assertions.d.mts) and [the implementation](../packages/npm/assertions.mjs). |
| Which files an app check can start                   | [Menu example](testing/app-checks.md), [menu data](../fixtures/app/menu.json), [reviewed file checks](../engine/internal/lifecycle/program.go)                                                                |
| How a picture changes a result                       | [Screenshot walkthrough](testing/visual-checks.md) and [pixel comparison](../engine/internal/visual/visual.go)                                                                                                |
| How an assistant connects                            | [Connection setup](../plugins/README.md), [tool definitions](../engine/internal/mcp/tools.go) and [permission tests](../engine/internal/mcp/server_test.go)                                                   |
| Which features are still planned                     | [Project backlog](../TODO.md). A passing page or form check alone cannot certify privacy, access control, protection against abuse or readiness for production.                                               |
| Who supplies the libraries, font and design elements | [Third-party sources](engineering/third-party-sources.md)                                                                                                                                                     |

### Files that tools read directly

The [root package file](../package.json) names commands such as `pnpm verify`. The [web](../apps/web/package.json) and [contracts](../packages/contracts/package.json) package files select their libraries. The [workspace list](../pnpm-workspace.yaml) connects these projects and the [lockfile](../pnpm-lock.yaml) records the versions used together. The [Go module](../engine/go.mod) selects the engine toolchain.

The [base TypeScript settings](../tsconfig.base.json) catch mistakes like reading a field that might be missing. [Web](../apps/web/tsconfig.json) and [contracts](../packages/contracts/tsconfig.json) extend those settings. [Formatting choices](../.prettierrc.json) keep source layouts consistent. The [website build settings](../apps/web/vercel.json) build the documentation site. The [verification workflow](../.github/workflows/ci.yml) runs repository checks on GitHub.

The [sample report](../apps/web/app/reports/sample.json) is checked byte for byte. Reformatting it can break the viewer. The [plugin description](../plugins/codex/.codex-plugin/plugin.json) and [catalog](../plugins/codex/marketplace.json) tell Codex where to find the local integration. Keep machine-readable files in the format expected by their readers.
