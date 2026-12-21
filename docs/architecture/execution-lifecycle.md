# Execution lifecycle

The CLI previews and runs approved, sequential Espresso HTTP and Americano browser plans against an existing test service. [Application plans](../testing/app-checks.md) can also build and start an approved Node service before checking its API or browser interface. It reports results on stdout. With explicit `--save` permission the runner also records each result locally and publishes the summary after the HTML report. [Targeted retests](../../engine/README.md#save-a-run-and-retest-a-fix) reuse the approval checks and scheduler. A job stops the app it started before publishing its summary. The operator approves builds, startup, test identities and mutating API requests separately.

## Full design

1. Inspect tooling and the authorized root. Explain unavailable browsers and ambiguous discovery.
2. Propose an expected outcome for each task. Obtain scope, identity, startup and mutation approvals as needed.
3. Validate schema and dependencies. Reject out-of-scope targets and record a normalized plan hash.
4. Attach to a healthy app or start the approved executable with its argument list. Track ownership and bound readiness waits.
5. Schedule independent tasks with per-task deadlines. Report every attempt, including blocked prerequisites and cancellation.
6. Redact and atomically persist results. Evaluate the strongest applicable verdict and release resources owned by the run.
7. Retest selected original assertions under a new linked run. Changed scope or weakened assertions require renewed approval.

## Outcomes

Task outcomes are PASS, FAIL, ERROR, SKIPPED and BLOCKED. A missing oracle is a coverage gap. Release verdicts use this precedence.

| Verdict              | Trigger                                                                 |
| -------------------- | ----------------------------------------------------------------------- |
| NOT READY            | Failed required assertion or confirmed high or critical release blocker |
| INCOMPLETE           | Required evidence missing or unverifiable, or execution cancelled       |
| REVIEW               | Optional gaps or warnings remain                                        |
| PASSED CHECKED SCOPE | All required assertions verified with no higher-priority condition      |

An infrastructure error cannot establish an application defect. No verdict certifies the entire product.

The separate [offline release review](../testing/production-readiness.md) verifies selected saved summaries against their original plans. It keeps the same failure precedence and reserves `PASSED CHECKED SCOPE` for individual test runs. Release evidence always leaves human checks for the actual build, operating environment and recovery procedures.
