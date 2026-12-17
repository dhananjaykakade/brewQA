# Assistant compatibility

## Results on 16 December 2026

These results apply to BrewQA 0.1.0-dev on Windows x64 with Go 1.26.12 and Node.js 24.22.1. Each client started in a fresh profile with an inspection-only configuration. The checks used each client's MCP management commands without submitting a model prompt.

| Host                                                                          | Status                                               | Observed evidence                                                                                                                                                                                                                                                                                                                           |
| ----------------------------------------------------------------------------- | ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [Claude Code](https://code.claude.com/docs/en/mcp) 2.1.348                    | Connected                                            | `claude mcp get brewqa` identified the project entry in `.mcp.json`. It reported pending approval, connected after approval and failed to connect when the project root moved.                                                                                                                                                              |
| [Cursor project configuration](https://docs.grok.com/build/agents-window/mcp) | Terminal compatibility verified. Desktop unverified. | [Grok Build](https://forum.cursor.com/t/cursor-is-now-grok-build/179623) 2.0.21 [terminal](https://docs.grok.com/build/features/mcp-servers) loaded `.cursor/mcp.json`. Its doctor refused the untrusted folder, then negotiated MCP 2025-11-25 after trust. The client listed all ten tools and the handshake failed after the root moved. |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) 0.74.0             | Connected                                            | `gemini mcp list` reported BrewQA disabled in an [untrusted folder](https://geminicli.com/docs/cli/trusted-folders/), connected after folder approval and disconnected after the root moved. Tool trust stayed false.                                                                                                                       |
| [Codex Cloud](https://learn.chatgpt.com/docs/environments/cloud-environments) | Hosted integration unverified                        | Each cloud task has its own workspace. Local absolute paths and the [local Codex app-server check](codex.md) cannot establish that a hosted agent loads the plugin. No cloud task was submitted.                                                                                                                                            |

The terminal tests establish server discovery and connectivity. Model selection of tools, interactive approval dialogs, the desktop editor and the legacy Cursor CLI remain untested. For a desktop check, use a disposable project, review the generated entry in MCP settings, enable it and confirm the ten [tools](mcp.md). Check that `brewqa_doctor` reports execution and saving disabled before asking for discovery.

## Repeat the native checks

Build the [local executable](../../plugins/README.md). Run only the commands for clients you have verified and trust. Replace the placeholders with paths to the real executables, including `.exe` on Windows. For Gemini CLI the Node.js bundle entry point is also accepted. Avoid shell wrappers.

```sh
node scripts/host-smoke.mjs claude PATH_TO_CLAUDE PATH_TO_BREWQA
node scripts/host-smoke.mjs gemini PATH_TO_GEMINI_JS PATH_TO_BREWQA
node scripts/host-smoke.mjs cursor PATH_TO_GROK PATH_TO_BREWQA
```

The [smoke test](../../scripts/host-smoke.mjs) creates a temporary home, a Vite fixture with spaces in its path and a private configuration directory. It passes a small environment without inherited API keys. It approves just the BrewQA project entry for Claude, the generated Gemini folder or the generated Cursor folder for the Grok command. It then moves the fixture to check that a broken server is detected. Claude and Gemini can exit successfully even when disconnected, so the check reads their status lines. It removes the temporary directory on exit and withholds raw client logs. Third-party clients may make network requests.

## Check the execution boundary

`pnpm check:go` runs [direct stdio tests](../../scripts/agents.mjs) without installing clients. It checks the exact command, root, arguments and client settings for all four local configurations, including Codex. In inspection mode a matching digest still returns `OPERATOR_APPROVAL_REQUIRED` with saving on or off. No HTTP request or evidence directory is allowed. Under a scoped grant each configuration must expose the seeded HTTP failure and link a successful targeted retest to the original run.

## What would verify Codex Cloud

On local Ubuntu x86-64 under WSL, all six Go MCP tests passed. A separate Linux process initialized MCP, listed ten tools, detected Vite and rejected a run with a matching digest in inspection mode. It created no report. This checks Linux compatibility only.

For a future authorized hosted check, use a synthetic checkout without credentials or private files. Build BrewQA inside that workspace, then run `go -C engine test -count=1 ./internal/mcp`. Generate a fresh inspection configuration with paths inside the workspace. If the host permits local stdio registration, verify the ten tools through the hosted client, call `brewqa_doctor` and confirm read-only `brewqa_discover` against the fixture. Record the environment, versions and results or the exact registration blocker. Keep local settings and captured evidence private.
