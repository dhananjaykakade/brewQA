# Test levels

| Level       | Current coverage                                                                        | Planned extension                                           |
| ----------- | --------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| Unit        | Branch policy, commit subjects, secret patterns, approval checks and verdict precedence | Browser scope and evidence redaction                        |
| Contract    | Draft TypeScript validator, JSON Schema and Go decoding of both examples                | Compatibility, migrations, result records and event streams |
| Build       | TypeScript, contract export, native CLI build and Next.js production output             | Platform-specific native binaries and install checks        |
| Integration | Temporary project fixtures, loopback HTTP, redirects and cancellation                   | Browser fixtures, process cleanup and isolation             |
| End to end  | Native discovery and offline plan preview                                               | Codex test, fix and retest using pinned assertions          |
| Performance | Protocol only                                                                           | Cold and warm measurements with fixture and tool versions   |

Unit and contract tests must be deterministic without an external application. Use isolated local services for integration tests. Any network-enabled audit must identify its source and failure mode.
