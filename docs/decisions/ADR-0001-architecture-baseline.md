# ADR 0001 • Architecture baseline

**Status** Approved design baseline for the repository. Implementation is incremental.

## Context

The project needs reproducible checks across coding assistants with a zero-spend operating target. Combining a hosted test service and a web app would couple test duration, customer data and hosting limits.

## Decision

Keep one repository with independently deployable Go and Next.js components. Connect them through versioned data formats. Distribute the native executable independently from the optional website.

## Consequences

Build and version boundaries must be explicit. The core must work offline after setup. Any hosted component needs a separate cost, eligibility and privacy review. See the [system overview](../architecture/system-overview.md).
