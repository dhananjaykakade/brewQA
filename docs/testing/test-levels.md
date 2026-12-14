# Test levels

| Level       | Current coverage                                                               | Planned extension                                                        |
| ----------- | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| Unit        | Branch policy, commit subjects and secret patterns                             | Scope decisions, redaction and verdict precedence                        |
| Contract    | Draft TypeScript validator, JSON Schema and Go decoding of the same example    | Compatibility, migrations, result records and event streams              |
| Build       | TypeScript, contract export, Go test compilation and Next.js production output | Platform-specific native binaries and install checks                     |
| Integration | Example shared between Go, contracts and web                                   | Local HTTP and browser fixtures, timeouts, process cleanup and isolation |
| End to end  | No runner yet                                                                  | Codex test, fix and retest using pinned assertions                       |
| Performance | Protocol only                                                                  | Cold and warm measurements with fixture and tool versions                |

Unit and contract tests must be deterministic without an external application. Use isolated local services for integration tests. Any network-enabled audit must identify its source and failure mode.
