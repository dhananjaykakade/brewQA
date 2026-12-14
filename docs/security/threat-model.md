# Threat model

The primary assets are source code, the authorized workspace, test accounts, app state and local evidence. Treat plans, repository content, browser content, tool output and imported reports as untrusted.

| Risk                                             | Required control                                            | Test before enabling the capability                                                          |
| ------------------------------------------------ | ----------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| A redirect escapes the target                    | Validate each destination before dispatch                   | An approved local fixture redirects to a disallowed origin and the second request is blocked |
| A project script executes unexpectedly           | Separate discovery from explicit argument-array approval    | Discovery cannot create a marker file                                                        |
| Page text instructs an assistant to expand scope | Enforce policy in the runner independently                  | An instruction in fixture text cannot change the plan hash or permissions                    |
| A report leaks secrets or runs active markup     | Redact before writing, escape HTML, restrict evidence paths | A synthetic canary and inert markup stay out of rendered output                              |
| A cancelled run leaves processes behind          | Track ownership, deadlines and cleanup                      | Terminate owned children and preserve a pre-existing service                                 |

The CLI confines project inspection to a chosen root, omits script bodies and limits HTTP to one direct loopback GET. Tests cover rejected origins, credential-bearing inputs, redirects and cancellation. Plan approval, browser controls and evidence handling remain future work.
