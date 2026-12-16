# Development instructions

## Windows setup

1. Install Git for Windows with its shell, a patched Node.js 24 release (or 22.13+ in the 22.x line) and Go 1.26.12 or a newer patched release from their official distributors. CI uses Go 1.26.12 for verification and security scans. Use PowerShell from the checkout root.
2. Install pnpm 10.15.1 once using `npm install --global pnpm@10.15.1` if it is missing. Review the package source before installation. In a restricted PowerShell session use `pnpm.cmd` and `npm.cmd`.
3. Confirm `git --version`, `node --version`, `pnpm --version`, `go version` and `go env GOROOT`. Restart the terminal after changing PATH.
4. Inspect the tree and branch. For a new change based on an existing main branch, run `git switch -c chore/local-setup main`. Preserve a current work branch if one already exists.
5. Read [the dependency policy](docs/engineering/dependency-policy.md) and `scripts/prepare.mjs`. Run `pnpm install --frozen-lockfile`. Husky configures this clone. Verify `git config --local --get core.hooksPath` returns `.husky/_`.

A source snapshot without Git metadata must first be reconciled with the intended Git checkout. On the first bootstrap only, if no lockfile has been created, generate one with `pnpm install --lockfile-only --ignore-scripts`, review every change and use the frozen install. Commit the reviewed lockfile alongside the manifests.

## Commands at the repository root

| Command                                  | Purpose                                                              |
| ---------------------------------------- | -------------------------------------------------------------------- |
| `pnpm dev`                               | Start the static preview on loopback                                 |
| `pnpm format` / `pnpm format:check`      | Rewrite supported files / check without writing                      |
| `pnpm lint` / `pnpm typecheck`           | ESLint with zero warnings / strict TypeScript                        |
| `pnpm test`                              | Repository rule tests and contract cases                             |
| `pnpm check:contracts`                   | Compile the draft schema and validate the example                    |
| `pnpm check:go`                          | Check formatting, vet, tests, CLI build and discovery                |
| `pnpm check:npm`                         | Build six targets and test an offline install with the bundled npm   |
| `pnpm package:native`                    | Keep a new private build under `packages/npm/dist/`                  |
| `pnpm check:repo` / `pnpm check:secrets` | Verify repository consistency / check local files for common secrets |
| `pnpm build`                             | Emit contract types, JavaScript and JSON Schema, then build Next.js  |
| `pnpm verify`                            | Run the local verification sequence used before push                 |

For Go changes, run `gofmt -w engine/contract_test.go` on the affected file. Inside `engine` run `go vet ./...` and `go test -v -count=1 ./...`. The CLI runs on demand.

## Run the native CLI on Windows

Start `pnpm dev` in one terminal. From the repository root in a second PowerShell terminal, run the following commands. Only use the HTTP check if the preview is your authorized test app on that port.

```powershell
Set-Location -LiteralPath .\engine
go build -trimpath -o .\bin\brewqa.exe ./cmd/brewqa
.\bin\brewqa.exe doctor --json
.\bin\brewqa.exe discover --root ..\apps\web --json
.\bin\brewqa.exe espresso --target http://127.0.0.1:3000 --path / --expect 200 --json
$LASTEXITCODE
```

Check [CLI behavior and exit codes](engine/README.md) before integrating it into a script.

## Debugging

Read the first failing command in the log and run it alone. Inspect `git diff` before and after formatting. Start the preview with `pnpm dev` and inspect the browser console and terminal independently. If port 3000 is occupied, use `pnpm --filter @brewqa/web exec next dev --hostname 127.0.0.1 --port 3100`. Leave existing processes running.

For a missing hook, verify the clone is writable and run `pnpm run prepare`. For a lock mismatch, reconcile the changed manifest and review a newly resolved lock before continuing. For restricted networks, use `pnpm install --offline --frozen-lockfile` only with a complete cache. An unavailable audit service leaves security verification pending. See [troubleshooting](docs/development/debugging.md).
