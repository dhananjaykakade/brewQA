# BrewQA

**You vibe. We verify.**

BrewQA is a local-first testing toolkit in development. An AI assistant will propose checks for a web app. A Go runner in the authorized workspace will verify those checks and retain local evidence. The design requires no BrewQA account, paid model API or hosted browser.

**Current stage • Engineering foundation.** This tree contains an example plan, contract checks, development tooling and a static Next.js engineering preview. There is no executable runner, published package, installed BrewQA plugin or hosted test service.

## Start here

Use Git, Node.js 24 (or 22.13 and later in the 22.x line), pnpm 10.15.1 and Go 1.26 with a current patch. Start from a work branch. Review [the hooks](docs/development/development-workflow.md) before installing.

```sh
pnpm install --frozen-lockfile
pnpm verify
pnpm dev
```

Open [the local preview](http://127.0.0.1:3000). It displays the sample JSON as text. It never sends the sample request.

## Explore the project

| Area                                                 | What you can inspect                                               |
| ---------------------------------------------------- | ------------------------------------------------------------------ |
| [Shared contracts](packages/contracts/README.md)     | Draft read-only HTTP plan, validation cases and JSON Schema export |
| [Engine](engine/README.md)                           | One Go module and the cross-language example test                  |
| [Web](apps/web/README.md)                            | Static engineering preview in Next.js App Router                   |
| [Architecture](docs/architecture/system-overview.md) | Execution boundaries and the architecture decisions                |
| [Backlog](TODO.md)                                   | Deliverables and acceptance criteria from P0 to P5                 |

See [Windows setup](INSTRUCTIONS.md), [contributing](CONTRIBUTING.md), [security reporting](SECURITY.md) and the [change log](CHANGELOG.md).

## License

The project owner has deferred the license decision. No open-source license has been granted for BrewQA yet. Dependencies retain their respective licenses.
