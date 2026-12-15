# Component architecture

The CLI calls `doctor`, `discovery`, `plan` and `httpcheck`. The plan package handles approval checks, retest selection, sequential dependency order and verdicts. The `browser` package drives a fresh headless Chromium process through private pipes. It uses the same loopback GET transport as HTTP checks. The `evidence` package stores bounded local records and renders offline reports. The table describes the longer-term design. Keep one Go module. Add packages with their first working implementation and tests.

| Planned component              | Owns                                                        | Boundary                                                                         |
| ------------------------------ | ----------------------------------------------------------- | -------------------------------------------------------------------------------- |
| discovery and plan             | Inspect approved paths and explain candidate checks         | Never start a script during discovery                                            |
| policy and runtime             | Resolve root, allowed origin, approvals and owned processes | No shell interpolation or implicit writes                                        |
| scheduler and cache            | Bounded task graph, deadlines and input fingerprints        | Serialize shared mutable fixtures and never label cached results as fresh passes |
| browser, httpcheck and build   | Typed actions, waits, assertions and subprocess outcomes    | Check redirects, isolate identities and require approval for builds              |
| evidence, report and readiness | Redacted artifacts, escaped HTML and verdict precedence     | Infrastructure errors retain their real status                                   |
| CLI and MCP                    | Human commands and local tool transport                     | Both consume the same enforcement path                                           |

Start with at most four lightweight workers, bounded by available CPUs, and at most two browser contexts. Test cancellation and cleanup before increasing concurrency. Reuse a browser process only within one run. Review adapter additions against the [dependency policy](../engineering/dependency-policy.md).
