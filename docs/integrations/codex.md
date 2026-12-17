# BrewQA for local Codex

Follow the [setup guide](../../plugins/README.md) to generate a private bundle. Run `codex plugin marketplace add ABSOLUTE_PATH_TO_GENERATED_CODEX_DIRECTORY`. Select BrewQA from the brewqa-local marketplace and install it. The [manifest](../../plugins/codex/.codex-plugin/plugin.json) loads a local MCP configuration and the [test workflow](../../plugins/codex/skills/test-with-brewqa/SKILL.md). The generator binds absolute paths so a change in working directory cannot silently select another project.

Try “Use BrewQA to discover my project and preview my test plan.” Confirm that the selected package and expected assertions are correct. Switch to an operator-approved configuration before asking Codex to run, inspect a failure and retest a fix. Codex caches local plugins. Reinstall after updating a generated bundle, and use a fresh session to check the grant. Never commit machine-specific settings.

## Reproduce the integration check

After building the CLI, run `node scripts/codex-smoke.mjs PATH_TO_NATIVE_CODEX PATH_TO_BREWQA` from the repository. Use actual executables, including the .exe extension on Windows. This optional smoke check uses the Codex 0.125.0 app-server protocol and a temporary Codex home. It installs the local plugin there, checks ten tools, drafts a page audit and capture from a Vite fixture and runs an HTTP plan with a seeded defect. The test changes the fixture to its clean response and verifies a linked retest including the prerequisite. The script makes no model turn and does not modify the user's installed plugins.

`pnpm check:go` separately tests the generated launch settings without a host installation. The [application example](../testing/app-checks.md) can start a service only with an explicit launch grant and a matching tool request. Public marketplace publication and [Codex Cloud support](host-compatibility.md#what-would-verify-codex-cloud) remain unverified.
