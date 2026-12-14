# Developer tools review

Checked on 14 December 2026 using the Windows user’s Codex CLI 0.125.0 profile. Its local skills listing reported all three names enabled with user scope. A separate isolated process using its own home did not inherit those entries. These are user-side development aids. No skill source belongs in BrewQA.

| Tool                                                                     | Local evidence                                                                                       | Upstream review and next action                                                                                                                                                                                                                                                                                                                                                      |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [UI UX Pro Max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) | `~/.codex/skills/ui-ux-pro-max/SKILL.md` plus Python data and scripts. Local release unknown.        | The reviewed [CLI manifest](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill/blob/main/cli/package.json) declares `ui-ux-pro-max-cli` 2.5.0. Its [initializer](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill/blob/main/cli/src/commands/init.ts) can copy templates, with a legacy download path. Review `uipro init --ai codex --global --dry-run` before updates. |
| [Hallmark](https://github.com/Nutlope/hallmark)                          | `~/.codex/skills/hallmark/SKILL.md` declares 2.0.0 and matches upstream’s declared version.          | The documented install uses `npx skills add nutlope/hallmark -g --agent codex`. Inspect the resolver and destination before running. The local installer copies files and can launch Node checks. Optional image helpers use network services. Leave optional settings hooks off.                                                                                                    |
| [Ponytail](https://github.com/DietrichGebert/ponytail)                   | `~/.codex/skills/ponytail/SKILL.md` exists as a standalone skill. The marketplace plugin was absent. | The reviewed [manifest](https://github.com/DietrichGebert/ponytail/blob/main/.codex-plugin/plugin.json) declares plugin 5.4.0. Marketplace retrieval was blocked. CLI 0.125.0 offers marketplace operations but lacks `plugin add`.                                                                                                                                                  |

Pre-existing skills were preserved without reinstalling or attesting to their original download provenance. Review new upstream versions and dependency scripts before making changes. Recheck the same user profile after restarting Codex.

## Pending Ponytail installation

In a compatible Codex version with authorized network access, inspect the exact revision, then use the upstream workflow in order.

```sh
codex plugin marketplace add DietrichGebert/ponytail
codex plugin add ponytail@ponytail
```

The [hook manifest](https://github.com/DietrichGebert/ponytail/blob/main/hooks/claude-codex-hooks.json) references Node handlers for session activation, subagent startup and prompt submission. The activation handler can inspect the checkout, run a Node mapping helper and write local state. The mode handler reads prompt data and can update flags. Review all handlers and their dependencies against the installed revision. Confirm which hooks the host actually offers in `/hooks`. Leave each untrusted until the user explicitly approves it. Confirm the plugin namespace in a fresh session. Do not infer plugin installation from a standalone skill.
