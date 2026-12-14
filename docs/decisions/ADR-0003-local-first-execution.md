# ADR 0003 • Local execution

**Status** Accepted design boundary.

## Context

Users may work in a desktop checkout, an IDE or a restricted agent runtime. Their app, browser, test data and permissions often exist only there.

## Decision

Run checks and store evidence in the authorized environment. Keep public web resources optional. Require explicit scope and approval even when an assistant supplies the plan. No mandatory account, model API, hosted browser or remote execution bridge.

## Consequences

Capability checks must describe unavailable tools honestly. Browser-only clients need an authorized runner or an imported report. Local evidence requires redaction, safe export, retention and cleanup. Cloud compatibility must be demonstrated separately.
