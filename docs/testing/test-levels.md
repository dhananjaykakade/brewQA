# Test levels

| Level       | Current coverage                                                                        | Planned extension                                         |
| ----------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| Unit        | Branch policy, commit subjects, secret patterns, approval checks and verdict precedence | Browser download and screenshot controls                  |
| Contract    | Draft TypeScript validator, JSON Schema and Go decoding of HTTP and browser examples    | Plan migration and cross-language report readers          |
| Build       | TypeScript, contract export, native CLI build and Next.js production output             | Platform-specific native binaries and install checks      |
| Integration | Loopback HTTP, redirects, cancellation, redacted evidence and linked retests            | More browser engines and build isolation                  |
| End to end  | Native preview, Chromium input, seeded failure, linked retest and console errors        | Codex test, fix and retest using pinned assertions        |
| Performance | Protocol only                                                                           | Cold and warm measurements with fixture and tool versions |

Unit and contract tests must be deterministic without an external application. Use isolated local services for integration tests. Any network-enabled audit must identify its source and failure mode.
