# Test strategy

The foundation exercises real repository rules, cross-language JSON decoding, accepted and rejected contract shapes and a production build. Go tests exercise CLI output, bounded project inspection, transport failures and status assertions on disposable loopback servers. GitHub Actions also runs the [Chromium fixture](../../fixtures/README.md) on Windows and Ubuntu. It exercises trusted input and clicks, asynchronous text assertions, a seeded failure, a clean retest, storage isolation, blocked requests, redaction and console errors. The local browser test is opt-in.

For the runner, define the expected outcome before examining observed behavior. Pair each deliberately defective app with an equivalent clean fixture. Include broken navigation, an incorrect expected total, console errors, a denied protected route and approved test sign-in. Record expected verdict, evidence and cleanup for each. Use a disposable database per mutable suite.

Compare clean and defective fixture outcomes, report false positives and preserve each retry. A missing browser, cancelled request or unreachable service must remain distinguishable from a failed assertion. Keep retests linked to the previous plan and require renewed approval for meaningful changes.

Use [local project regressions](../../projects/README.md) to check a reviewed build, an invoice editor, a client-side route or an anonymous form structure against a known failure. Keep private inputs out of CI. The [field inventory](form-discovery.md) covers one browser state at a time.

In the [rendered order](rendered-workflows.md), keep the HTTP status and drink summary identical. Change only the shop’s availability. Check that the marked error wins, that three of four text checks were confirmed and that a new visit confirms all four after the fix. Test blank, hidden, covered and busy results independently.

For [replay](record-replay.md), change a label without changing the test ID, path or status. Check that the old action is blocked at its exact step, then restore the control and retest. Reject stale approvals and tampered files before a visit. Verify that cancellation saves nothing and that neither recordings nor reports include sample answers.

Use the [receipt comparison](qa-adapters.md) to choose which checks to combine. A page can return 200 with the wrong order status. A mouse click can succeed when a keyboard user cannot reach the same button.

Follow [test levels](test-levels.md), [quality gates](quality-gates.md) and the [measurement protocol](../../benchmarks/README.md).
