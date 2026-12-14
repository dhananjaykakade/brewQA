# ADR 0002 • Native Go engine

**Status** Accepted for the design. The first CLI uses the Go standard library for flags, project inspection and loopback HTTP.

## Context

A CLI should start quickly, handle independent checks with bounded resources and ship to users who have no Go toolchain.

## Decision

Use one Go module. Keep CLI, local MCP and test adapters in a shared process where feasible. Prefer the standard library. Evaluate Cobra, the official Go MCP SDK and chromedp when each becomes necessary.

## Consequences

Native binaries need platform builds and smoke tests. A browser remains a separate installed prerequisite. Avoid C-dependent packages until their cross-compilation cost is justified. Benchmark real startup and browser behavior before making speed claims.
