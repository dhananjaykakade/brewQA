# Test strategy

The foundation exercises real repository rules, cross-language JSON decoding, accepted and rejected contract shapes and a production build. Go tests exercise CLI output, bounded project inspection, transport failures and status assertions on disposable loopback servers. Browser checks are planned.

For the runner, define the expected outcome before examining observed behavior. Pair each deliberately defective app with an equivalent clean fixture. Include broken navigation, an incorrect expected total, console errors, a denied protected route and approved test sign-in. Record expected verdict, evidence and cleanup for each. Use a disposable database per mutable suite.

Compare clean and defective fixture outcomes, report false positives and preserve each retry. A missing browser, cancelled request or unreachable service must remain distinguishable from a failed assertion. Keep retests linked to the previous plan and require renewed approval for meaningful changes.

Follow [test levels](test-levels.md), [quality gates](quality-gates.md) and the [measurement protocol](../../benchmarks/README.md).
