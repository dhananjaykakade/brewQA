# Debugging

| Symptom                   | Check                                                   | Next action                                                             |
| ------------------------- | ------------------------------------------------------- | ----------------------------------------------------------------------- |
| Wrong Node or Go version  | `Get-Command node,go,pnpm` and `go env GOROOT`          | Fix the active terminal PATH and start a new shell                      |
| Frozen install fails      | Compare importers in pnpm-lock.yaml with each manifest  | Reconcile intentional changes and review a new resolution               |
| Git hook missing          | Inspect `git config --show-origin --get core.hooksPath` | Resolve any existing hook manager with the owner before running prepare |
| Go example test fails     | Run `go test -v -count=1 ./...` from engine             | Compare JSON field types with the pinned example                        |
| Contract mismatch         | Run `pnpm check:contracts` and `pnpm test`              | Check schema version, unknown fields and per-task values                |
| Preview build fails       | Run `pnpm typecheck` then `pnpm build`                  | Resolve the first failing workspace and confirm matching React packages |
| Audit service unreachable | Review network and registry configuration               | Retry through approved infrastructure and retain the pending result     |

For permission failures, confirm the checkout belongs to the expected user. Never enable global wildcard trust, disable hooks or expose secrets in a bug report.
