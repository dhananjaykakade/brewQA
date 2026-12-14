# BrewQA

**You vibe. We verify.**

BrewQA is a local-first testing toolkit in development. An AI assistant will propose checks for a web app. A Go runner in the authorized workspace will verify those checks and retain local evidence. The design requires no BrewQA account, paid model API or hosted browser.

**Current stage** The development CLI can inspect local prerequisites, discover candidate routes in a web project and check one HTTP status on an explicitly selected loopback test server. The Next.js preview shows a draft plan. Plan execution, browser automation, MCP and npm distribution are still in development.

## Start here

Use Git, Node.js 24 (or 22.13 and later in the 22.x line), pnpm 10.15.1 and Go 1.26.12 or a newer patched release. Start from a work branch. Review [the hooks](docs/development/development-workflow.md) before installing.

```sh
pnpm install --frozen-lockfile
pnpm verify
pnpm dev
```

Open [the local preview](http://127.0.0.1:3000). It displays the sample JSON as text. It never sends the sample request.

## Try the CLI

With the preview running, open a second terminal at the repository root. Only target a local test app you control.

```sh
cd engine
go run ./cmd/brewqa doctor --json
go run ./cmd/brewqa discover --root ../apps/web --json
go run ./cmd/brewqa espresso --target http://127.0.0.1:3000 --path / --expect 200 --json
```

A matching response produces `PASS`. An unexpected status produces `FAIL`. Discovery lists candidates without requesting any of them. See the [CLI guide](engine/README.md) for limits and native exit codes.

## Explore the project

| Area                                                 | What you can inspect                                                     |
| ---------------------------------------------------- | ------------------------------------------------------------------------ |
| [Shared contracts](packages/contracts/README.md)     | Draft read-only HTTP plan, validation cases and JSON Schema export       |
| [Engine](engine/README.md)                           | Go CLI, local discovery, HTTP checks and the cross-language example test |
| [Web](apps/web/README.md)                            | Static engineering preview in Next.js App Router                         |
| [Architecture](docs/architecture/system-overview.md) | Execution boundaries and the architecture decisions                      |
| [Backlog](TODO.md)                                   | Deliverables and acceptance criteria from P0 to P5                       |

See [Windows setup](INSTRUCTIONS.md), [contributing](CONTRIBUTING.md), [security reporting](SECURITY.md) and the [change log](CHANGELOG.md).

## License

The project owner has deferred the license decision. No open-source license has been granted for BrewQA yet. Dependencies retain their respective licenses.
