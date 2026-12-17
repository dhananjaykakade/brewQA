# Repository structure

| Location                    | Responsibility                                               |
| --------------------------- | ------------------------------------------------------------ |
| `apps/web`                  | App Router preview and future public site                    |
| `engine`                    | Local Go CLI, inspection, HTTP checks and compatibility test |
| `packages/contracts`        | Authoritative schema source, fixture and validation tests    |
| `packages/npm`              | Private CLI launcher, typed assertions and consumer tests    |
| `plugins`                   | Integration scope and support status                         |
| `fixtures` and `benchmarks` | Test-data conventions and measurement protocol               |
| `scripts` and `.husky`      | Cross-platform checks and Git entry points                   |
| `.github`                   | Workflow, dependency updates, issue forms and PR template    |
| `docs`                      | Design decisions, workflow, security and release notes       |

The module is self-contained. Run Go commands inside `engine`. Run pnpm tasks at the root. Generated files stay out of Git. Keep personal development prompts and user-installed Codex skills out of the checkout.
