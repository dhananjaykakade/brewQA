# Review a release with BrewQA

A checkout page can return HTTP 200 while telling a customer their order failed. A successful order can still disappear when they sign back in. Use `brewqa readiness` to see what your team checked, what failed and which questions still need an answer.

**A person decides whether to release.** This offline review reads selected evidence. It never starts the app, visits a website, signs in, contacts a registry, reruns tests or writes a report.

## Try it without an app

From the repository root, build the [development CLI](../../engine/README.md). On Windows, add `.exe` to the build output and executable paths.

```sh
go -C engine build -o ./bin/brewqa ./cmd/brewqa
./engine/bin/brewqa readiness --root .
```

With no evidence selected you get `INCOMPLETE`. This is the starting checklist. The command does not search your folders for tests, plans or secrets.

Try a [synthetic security example](security-review.md) next.

```sh
./engine/bin/brewqa readiness --root fixtures/security --source observe.mjs --controls controls.json --limit 2 --audit audit.json
```

The invented audit contains a high-severity package finding. Expect `NOT READY` with one blocker, eight gaps and four completed comparisons. File 3 is `audit.json`, the third file you named. Open the original report privately and have a developer verify that it belongs to this build. Review the affected package, test a compatible fix and supply a fresh report.

The [security evidence count](security-review.md#how-much-did-we-check) for this example is **3 of 5**. The source, controls and audit were evaluated. The browser asset and dependency list are missing. The audit still blocks release. In JSON, `readiness.securityCoverage` gives the same counts as a separate security review of those inputs. Saved browser visits alone leave this count at zero.

## Read the decision

| First applicable result | Exit | What to do                                                                                                                                                                 |
| ----------------------- | ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **NOT READY**           | 1    | Stop and investigate a failed required test or a high or critical finding in the supplied dependency, query or access evidence. Gaps are still listed.                     |
| **INCOMPLETE**          | 2    | Collect missing evidence. Check that each run belongs to the selected plan and that interrupted tests completed. Invalid command options also exit 2.                      |
| **REVIEW**              | 3    | The local checklist has evidence for every category. Review warnings and the five manual questions before deciding. This result provides no automatic deployment approval. |

A possible credential match needs private confirmation. Optional failures and rate-limit mismatches also stay visible for review. Treat a severe signal as a reason to investigate before release. The tool cannot prove that a secret is active or that a live service is vulnerable.

If the result mentions a temporary browser profile, the test computer could not finish cleaning up after the visit. For example, a Windows helper can keep a file open after the browser closes. BrewQA retries cleanup during shutdown without repeating any page actions. If cleanup still fails, the saved check reports `BROWSER_PROFILE_CLEANUP`. Have the operator confirm that the temporary test data is gone before repeating the check. A matching page result alone leaves this check incomplete.

## Use your own saved runs

1. Choose one trusted, isolated workspace. Gather [saved results](../../engine/README.md#save-a-run-and-retest-a-fix) for the same candidate build. Each original test needs its own review and approvals before it can run. `--save` belongs on the original test.
2. Locate the plan file and the run ID printed by that test. A run ID looks like 32 lowercase hexadecimal characters. Keep those references private.
3. Supply one `--plan FILE --run ID` pair per result. Replace the example names and uppercase placeholders below with your own relative paths and IDs. You can start with one pair and add others.

```sh
./engine/bin/brewqa readiness --root . --plan app.json --run APP_RUN_ID --plan rules.json --run RULE_RUN_ID --plan order.json --run ORDER_RUN_ID --source src/order.ts --bundle public/app.js --manifest package.json --audit audit.json --controls controls.json --limit 2
```

For a [recorded visit](record-replay.md), use `--plan menu.json --recording RECORDING_ID --run REPLAY_RUN_ID`. The recording fixes the expected actions. Without the correct recording the replay leaves a gap.

Use up to eight different run IDs. Numbering starts at one, in the order you provided the runs. Check numbers follow the saved execution order inside each run. Security files have their own numbering. The [security file limits](security-review.md#choose-the-files) apply across all selected security files. The cooperative inspection deadline is ten seconds.

### What counts as evidence

| Area              | What to supply                                                                                                                                                                                             |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Build and startup | A [local application run](app-checks.md) with a successful required build and an approved startup health check. API, sign-in and sign-out results also appear when present.                                |
| Business rules    | Required [valid, invalid and boundary examples](business-rules.md) agreed with the owner. For instance, check an ordinary discount, a discount over the limit and the exact limit.                         |
| Visible workflow  | A required [rendered journey](rendered-workflows.md) or replay with at least two visible checkpoints. A successful status request alone cannot fill this gap.                                              |
| Security          | Named source and browser files, a dependency inventory, an npm audit v2 report or [pnpm summary](security-review.md#check-a-pnpm-lockfile-offline) and isolated query, access and rate-limit observations. |

This starter checklist assumes a web app with a build and a local service. If an area does not apply to your product, record that decision with the release owner. BrewQA leaves the gap visible.

A partial retest covers only the repeated checks. It cannot fill a full-plan requirement. If you select both a failed checkout and its successful retest, both remain visible. Once a fix is ready, save a fresh full run with the same expectations and select that run for the new assessment.

The reviewer verifies the stored summary, plan fingerprint, task ordering, original expectations and result consistency. An edited plan or damaged summary leaves a gap. Checksums cannot identify an author. The reviewer cannot confirm the source revision, deployment, age or completeness of your selection. Keep the workspace stable during review.

## What the release owner still needs

- Confirm the evidence describes the intended build and environment. Review any untested routes, custom controls and business rules.
- Review deployment configuration, role permissions, secret storage, alerts and who will respond.
- In a disposable database, save an invented record, start a fresh session, read it back and verify cleanup. A confirmation message alone cannot prove persistence.
- Check external services in their sandboxes, including failures. Use approved sample uploads and test payment methods only.
- Rehearse a restore and rollback in isolation. Verify the recovered data is usable.

## Reproduce the complete example

The [combined regression test](../../engine/cmd/brewqa/readiness_test.go) uses the café app and browser fixtures in a temporary folder. With Node and Chrome installed, run this from PowerShell in the repository root.

```powershell
$env:BREWQA_TEST_BROWSER = 'chrome'
go -C engine test -count=1 -v -run '^TestAppLifecycleAndRetest$/^offline_readiness_after_three_plans$' ./cmd/brewqa
```

Look for a pass on the named subtest. It saves eight local application results, four rule examples and one rendered workflow. After the servers stop, P1 combines those 13 results with seven security checks using sample files and synthetic observations. All 20 comparisons complete and the release decision stays `REVIEW`.

For integration, add `--json`. Read `readiness.verdict`, `blockers`, `missing`, `review`, `checked` and `manual`. Output omits file paths, run IDs, browser values, targets, original task names and raw errors. Review even these redacted details before sharing.
