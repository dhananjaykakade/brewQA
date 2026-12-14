# Data contracts

The [draft plan source](../../packages/contracts/src/plan.ts) produces a TypeScript type and draft-07 JSON Schema for the [Espresso example](../../packages/contracts/examples/espresso-http.v1.json). Build with `pnpm --filter @brewqa/contracts build`. The schema file is emitted under `packages/contracts/dist/`. Tests exercise the TypeScript validator, JSON Schema and a Go decoder.

The subset accepts schema version 1.0, a separate HTTP or HTTPS origin without embedded user information, the espresso profile and one or more GET tasks with IDs, paths, expected status, deadline, dependencies and a required flag. The example uses the exact values on page 8. It is a test fixture only. Structural validation does not establish target safety, scope, dependency correctness or permission.

## Proposed records

- A run links a plan hash, engine version, app fingerprint, environment, timestamps and coverage.
- A result tracks attempts, elapsed time, expected and observed behavior, typed errors and evidence references.
- A finding carries a stable ID, severity, confidence, affected area, reproduction steps and test IDs.
- An event carries run ID, monotonic sequence, time, task and redacted payload.

Before freezing v1, specify size limits, canonical hashing, unknown-field handling and migration behavior. Reject unsupported versions. Keep the old reader and fixtures during an explicitly documented transition.
