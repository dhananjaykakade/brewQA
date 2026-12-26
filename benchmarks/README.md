# Benchmark protocol

Run either command from the repository root with the [development tools](../INSTRUCTIONS.md) on PATH. Each builds the native CLI and a measurement worker in a temporary directory, inspects a synthetic Next.js project, runs a fixed plan against its own loopback server and writes one JSON report to stdout. No app, credentials or uploads are required.

```sh
pnpm --silent benchmark
pnpm --silent benchmark --browser chrome
```

The default Espresso plan expects a 200 response followed by a dependent 404. The optional Americano plan fills a name, clicks a button and checks the resulting greeting. Select an installed `chrome`, `chromium` or `edge` on Windows or Linux. The worker accepts no custom command, target or plan. It pins the fixture digest in memory and uses the normal approval and execution path.

## Reading the report

Five sequential batches produce **five cold and twenty warm trials**. Each batch starts a fresh Go worker, temporary project and loopback server. The first iteration is cold. Four more reuse the process and fixture. CLI startup is measured separately with a new executable path per batch and a new process on every launch. OS and disk caches are left intact. The timers exclude compilation and setup and teardown of the temporary project and server.

Every browser trial launches a **new headless browser with a disposable profile**, including warm trials. The browser suite includes startup, the interaction, resource sampling, shutdown and profile removal. As the plan contains one task, the first result and full suite timings will be close.

| Field            | Measurement                                                                                                                                                          |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `startupNs`      | Parent-observed time to launch the native CLI with `--version` and wait for exit                                                                                     |
| `discoveryNs`    | Inspect a Next.js manifest and find its home page without running project code                                                                                       |
| `firstResultNs`  | Time from entering the approved plan runner to the first result callback                                                                                             |
| `suiteNs`        | Same start through the final verdict for the selected plan                                                                                                           |
| `reportNs`       | Record events, render HTML, publish the local summary and close the evidence writer                                                                                  |
| `allocatedBytes` | Go heap bytes allocated during the iteration, including the in-process test server. This excludes the separate CLI launch and does not measure peak resident memory. |

Each group includes raw trials and separate nearest-rank p50 and p95 values. Divide nanoseconds by 1,000,000 for milliseconds. The first result is part of the suite time. With five cold samples, p95 is the maximum.

Failed launches and failed iterations are counted independently. A failed iteration is excluded from all suite percentiles. A zero on a failed row can indicate a skipped phase. Empty series have null percentiles. `flakyScenarios` counts scenarios with both successes and failures within the group. There are two scenarios, startup and the engine suite. A failed sample produces a nonzero exit after printing the report. An incomplete or malformed worker batch aborts the measurement.

Compare runs using the recorded OS, CPU, memory, Node and Go versions, Git revision, task count and worker cap. `modified` flags local changes under `engine` or `benchmarks`. Each zero-based batch indexes `planSha256` because the temporary port is part of the approved digest.

## Browser resources

The worker queries the browser over its private pipe after the assertion and before shutdown. The report records the product version, verifies a consistent version across successful samples and omits process IDs. Memory is sampled once. These values do not measure peaks.

| Process                                    | CPU time                                                              | Resident memory    |
| ------------------------------------------ | --------------------------------------------------------------------- | ------------------ |
| Go worker, including the loopback server   | `runnerCpuNs` from the start of the plan through sampling             | `runnerRssBytes`   |
| Browser process                            | `browserCpuNs` since launch                                           | `browserRssBytes`  |
| Live helpers reported by the owned browser | `childrenCpuNs` summed across `childCount` helpers since each started | `childrenRssBytes` |

CPU time adds work across threads and can exceed elapsed time. Short worker samples can read zero on Windows due to timer resolution. Windows reports the working set and Linux uses approximate resident pages from `/proc`. Summing these values can count shared pages more than once. Helpers that exited before sampling are outside the snapshot.

An unavailable installation yields `BROWSER_MISSING`. Unsupported resource counters or an unreadable process yield `RESOURCE_FAILED`. Both count as failed trials. A batch with no successful browser measurements contributes no version. If all batches fail, the browser version and suite percentiles are null.

## Compare check coverage

Run the [QA comparison](../docs/testing/qa-adapters.md) separately. Each invocation exercises 21 fixed cases, including intentional failures and changes that a particular check misses. Only run this command if you approve temporary screenshots of the sample receipt.

```sh
pnpm --silent benchmark:adapters --browser chrome --allow-screenshots
```

Repeat five times for the guide's comparison. Each timed call starts a new CLI process. These samples use different timing boundaries from the cold and warm groups above. The separate axe-core and keyboard exercises are described in the guide.

## Remaining coverage

Measure npm launcher overhead separately. Compare equivalent assertions before selecting another adapter. Use the same trial counts and report failures with raw timings. Blueprint targets remain hypotheses.
