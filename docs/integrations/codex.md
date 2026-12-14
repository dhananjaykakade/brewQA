# Codex integration plan

The current development environment has user-side coding aids. These are distinct from a BrewQA integration. See the [tool review](../development/development-tools.md).

Start with Codex desktop and CLI. A future skill should check capabilities, discover the approved project, propose a plan, ask for scoped permissions, invoke the local runner and summarize verified results. Keep errors, skipped checks and missing coverage visible.

Acceptance requires demonstrating a seeded failure, an approved fix and a linked retest with the original assertion. Verify binary availability, browser startup, local networking and process cleanup separately in Codex Cloud. Do not advertise cloud support before that exercise succeeds.
