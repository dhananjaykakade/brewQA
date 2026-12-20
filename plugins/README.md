# Connect BrewQA to a local assistant

Build the Go executable with the [engine prerequisites](../engine/README.md). From the repository root on macOS or Linux run the following.

```sh
(cd engine && go build -trimpath -o bin/brewqa ./cmd/brewqa)
node plugins/configure.mjs --bin engine/bin/brewqa --root . --out .brewqa-hosts
```

On Windows use PowerShell.

```powershell
Push-Location engine
go build -trimpath -o bin/brewqa.exe ./cmd/brewqa
Pop-Location
node plugins/configure.mjs --bin engine/bin/brewqa.exe --root . --out .brewqa-hosts
```

Use an absolute path to your own local test project in place of `.`. The generator uses Node built-ins and writes a new directory only. Keep it private and outside shared history. Never overwrite existing client settings. Review the absolute executable and root paths before trusting a configuration. Rebuild the executable when updating BrewQA.

| Host                                                       | File inside the output         | How to use it                                                                                                 | Evidence                                                  |
| ---------------------------------------------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| [Codex](../docs/integrations/codex.md)                     | `codex/`                       | Add this directory as a local marketplace, then enable BrewQA                                                 | Installed CLI app server tested with a disposable profile |
| [Claude Code](https://code.claude.com/docs/en/mcp)         | `claude/.mcp.json`             | Merge the brewqa entry under mcpServers in the project's `.mcp.json`. Approve it and inspect `/mcp`           | Project approval and connection tested                    |
| [Cursor](https://docs.grok.com/build/agents-window/mcp)    | `cursor/.cursor/mcp.json`      | Merge under mcpServers in the project's `.cursor/mcp.json` and enable the server in MCP settings              | Grok Build terminal listed ten tools. Desktop unverified. |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) | `gemini/.gemini/settings.json` | Merge under mcpServers in the project's `.gemini/settings.json`. Keep tool trust off. Check `gemini mcp list` | Folder trust and connection tested                        |

Review the [compatibility results and test commands](../docs/integrations/host-compatibility.md) before enabling a client. The generator rejects repeated options. A client connection alone grants no permission to run a plan.

## Try discovery first

Ask the assistant to “Use BrewQA to inspect this project, list route candidates by package and explain what remains untested.” A default launch permits inspection and plan preview. A reviewed file is required for execution. Never send credentials or confidential plan literals to a model.

## Enable one reviewed plan

1. Start a test app you control. To try the supplied two-page demo, run `node fixtures/browser/serve.mjs clean` from the BrewQA checkout.
2. From another terminal run `engine/bin/brewqa plan --root . --plan packages/contracts/examples/americano-journey.v1.2.json`. Review every request, interaction and assertion. On Windows append `.exe` to the executable.
3. If approved, generate a fresh bundle. Use the same root as the preview and replace the placeholder with the reviewed digest. For HTTP omit `--browser chrome`. Omit `--allow-save` to forbid persistent reports.

```sh
node plugins/configure.mjs --bin engine/bin/brewqa --root . --out .brewqa-hosts-run --target http://127.0.0.1:4173 --approve REVIEWED_SHA256 --browser chrome --allow-save
```

4. Replace only the BrewQA configuration in your host, or reinstall the regenerated Codex plugin. Reconnect and check `brewqa_doctor`. Ask to run the reviewed plan, save the local result if desired, explain any failure, and retest the same assertion after an approved fix.
5. Stop the fixture and remove the grant or switch back to a read-only configuration. Each grant can be reused while configured. Protect the configuration and binary from writes by untrusted projects and agents. A local user who can rewrite them can also replace the runner.

See [MCP operations](../docs/integrations/mcp.md) for arguments, job lifetimes and cancellation.

## Application plans

For [version 1.3](../docs/testing/app-checks.md), add only the required `--allow-build`, `--allow-start`, `--allow-auth` and `--allow-write` flags to the pinned configuration command. For build or startup the generator pins the absolute path of the Node executable running it. Review that path and the [per-call flags](../docs/integrations/mcp.md#execution-grants). Supply any test identity through the operator-managed server environment. Never store it in a plugin, project setting or prompt.

## Plan drafts and visual checks

In inspection mode ask the host assistant to propose checks using `brewqa_discover` and `brewqa_draft`. Hosts that support MCP prompts can start with `brewqa_generate_plan`. The [visual walkthrough](../docs/testing/visual-checks.md) includes a sample goal, tool input and the steps for reviewing a baseline.

For an approved capture or comparison, add `--allow-screenshots` to the generator with the exact target, approved hash, browser and `--allow-save`. A run must also request `save: true` and `screenshots: true`. Keep images on the local machine. The tools return image hashes, counts and outcomes only.

For a [guided form check](../docs/testing/form-journeys.md), review the choice, synthetic values and expected result. If the plan rehearses Submit, the operator must set `--allow-submit` with the pinned browser, target and fingerprint. Request `submit: true` on that run or retest. This permits only the reviewed local event. Leave it off for an inspection. Field inventories and suggestions stay in the local CLI.

For [business rules](../docs/testing/business-rules.md), confirm examples and limits with the owner before drafting. With approval to audit the page, label each check `valid`, `invalid` or `boundary` using `ruleCase`. For example, ask whether a 100% discount should leave a zero total. Read `rule.expected` and `rule.observed` alongside the outcome. A general `invalid` expectation can pass when the app marks the field `ariaInvalid`. A blocked step cannot prove that a discount was refused.

For [rendered workflows](../docs/testing/rendered-workflows.md), ask which text proves each screen is ready and which error panel means stop. For example, the coffee shop can show the correct drink alongside an error. Use `errorTestId` on each audited task and check the visible text at the start, after important actions and at the end. Keep approval separate from drafting.
