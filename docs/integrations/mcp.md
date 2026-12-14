# Local MCP design

Use the official Go MCP SDK over stdio for the initial transport. Keep stdout exclusive to protocol messages and route diagnostics to stderr. No MCP server ships in this foundation.

| Planned operation | Contract                                                         |
| ----------------- | ---------------------------------------------------------------- |
| doctor, discover  | Report tool availability and an approved workspace manifest      |
| plan              | Validate the draft, return normalized hash and missing approvals |
| run               | Accept a verified plan identifier and return a run ID            |
| status, cancel    | Provide progress or terminate owned work safely                  |
| failures, report  | Return bounded, redacted findings and local references           |
| retest            | Link a new run to approved prior assertions                      |

Keep authorization in the same policy implementation as the CLI. Handle client disconnects and partial results. A remote planning experiment needs a separate decision and must never launch local processes or fetch arbitrary URLs.
