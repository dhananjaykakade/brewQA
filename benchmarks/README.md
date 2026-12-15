# Benchmark protocol

Run `pnpm --silent benchmark` from the repository root with the [development tools](../INSTRUCTIONS.md) on PATH. The command writes one JSON report to stdout. It accepts no arguments, builds the native CLI and a measurement worker in a temporary directory, and runs only a synthetic Next.js project and an owned loopback HTTP fixture. It needs no running app, credentials or browser. No report is uploaded.

## Reading the report

Five sequential batches produce **five cold and twenty warm trials**. Each batch starts a fresh Go worker, temporary project and loopback server. The first iteration is cold. Four more reuse the process and fixture. CLI startup is measured separately with a new executable path per batch and a new process on every launch. OS and disk caches are left intact. Builds, fixture creation and cleanup are outside the timers.

| Field            | Measurement                                                                                                                                                          |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `startupNs`      | Parent-observed time to launch the native CLI with `--version` and wait for exit                                                                                     |
| `discoveryNs`    | Inspect a Next.js manifest and find its home page without running project code                                                                                       |
| `firstResultNs`  | Time from entering the approved plan runner to the first result callback                                                                                             |
| `suiteNs`        | Same start through the final verdict for a 200 response and a dependent expected 404                                                                                 |
| `reportNs`       | Record events, render HTML, publish the local summary and close the evidence writer                                                                                  |
| `allocatedBytes` | Go heap bytes allocated during the iteration, including the in-process test server. This excludes the separate CLI launch and does not measure peak resident memory. |

Each group includes raw trials and separate nearest-rank p50 and p95 values. Divide nanoseconds by 1,000,000 for milliseconds. The first result is part of the suite time. With five cold samples, p95 is the maximum.

Failed launches and failed iterations are counted independently. A failed iteration is excluded from all suite percentiles. A zero on a failed row can indicate a skipped phase. Empty series have null percentiles. `flakyScenarios` counts scenarios with both successes and failures within the group. There are two scenarios, startup and the engine suite. A failed sample produces a nonzero exit after printing the report. An incomplete or malformed worker batch aborts the measurement.

Compare runs using the recorded OS, CPU, memory, Node and Go versions, Git revision, task count and worker cap. `modified` flags local changes under `engine` or `benchmarks`. Each zero-based batch indexes `planSha256` because the temporary port is part of the approved digest.

## Remaining coverage

Measure Chromium interactions and record browser versions and separate runner, browser and child resource use. Compare equivalent assertions before selecting another adapter. Measure npm launcher overhead separately once packaging exists. Use the same trial counts and report failures with raw timings. Blueprint targets remain hypotheses.
