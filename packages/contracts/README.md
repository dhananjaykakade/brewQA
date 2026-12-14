# Contracts

The [schema](src/plan.ts) describes the [read-only Espresso example](examples/espresso-http.v1.json). This is a draft subset. A valid shape alone grants no access to the target.

From the root, `pnpm check:contracts` checks the example against a generated draft-07 schema. `pnpm test` exercises rejection paths in both validators. `pnpm --filter @brewqa/contracts build` generates `dist/plan.d.ts` and `dist/espresso-http.v1.schema.json`.

Change the source and rerun the [cross-language test](../../engine/contract_test.go) before publishing a new schema version.
