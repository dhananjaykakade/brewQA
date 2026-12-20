# Contracts

The [schema](src/plan.ts) describes the [read-only Espresso example](examples/espresso-http.v1.json). This is a draft subset. A valid shape alone grants no access to the target.

From the root, `pnpm check:contracts` checks the example against a generated draft-07 schema. `pnpm test` exercises rejection paths in both validators. `pnpm --filter @brewqa/contracts build` generates `dist/plan.d.ts` and `dist/espresso-http.v1.schema.json`.

The [Americano 1.1 fixture](examples/americano-browser.v1.1.json) uses the separate `browserPlanSchema` and `AmericanoBrowserPlan` exports from `./plan`. The build generates `dist/americano-browser.v1.1.schema.json`. It describes bounded interactions, named assets and an HTTP 200 expectation. The Go runner applies additional execution policy.

The [Americano 1.2 journey](examples/americano-journey.v1.2.json) adds approved navigation, option selection and state assertions. Use `journeyPlanSchema`, `AmericanoJourneyPlan` and the generated `dist/americano-journey.v1.2.schema.json`.

The [application suite](examples/americano-app.v1.3.json) adds build, startup, API and session tasks alongside browser checks. Use `suitePlanSchema`, `AmericanoAppPlan` and `dist/americano-app.v1.3.schema.json`. Follow the [example guide](../../docs/testing/app-checks.md) to review and run the fixture.

The [visual example](examples/americano-visual.v1.4.json) adds optional browser page checks and capture or comparison of private PNGs. Use `visualPlanSchema`, `AmericanoVisualPlan` and `dist/americano-visual.v1.4.schema.json`. Read the [migration notes](../../docs/architecture/data-contracts.md#visual-browser-tasks-in-14).

The [form example](examples/americano-forms.v1.5.json) checks conditional fields, validation and Back. Use `formPlanSchema`, `AmericanoFormPlan` and `dist/americano-forms.v1.5.schema.json`. Version 1.5 requires audited browser steps and a separate grant for a local Submit rehearsal. Read the [migration notes](../../docs/architecture/data-contracts.md#guided-form-visits-in-15) and [try the walkthrough](../../docs/testing/form-journeys.md).

The [rule example](examples/americano-rules.v1.6.json) checks ordinary, invalid and boundary group sizes. Use `rulePlanSchema`, `AmericanoRulePlan` and `dist/americano-rules.v1.6.schema.json`. The runner also verifies that the last comparison fits the example. See the [migration notes](../../docs/architecture/data-contracts.md#validation-and-business-rules-in-16) and [worked example](../../docs/testing/business-rules.md).

The [workflow example](examples/americano-workflow.v1.7.json) checks visible results and names the order error that must stop the visit. Use `workflowPlanSchema`, `AmericanoWorkflowPlan` and `dist/americano-workflow.v1.7.schema.json`. Read the [migration notes](../../docs/architecture/data-contracts.md#rendered-workflows-in-17) and [retest the coffee order](../../docs/testing/rendered-workflows.md).

The [recording menu](examples/americano-recording.v1.8.json) fixes two visible checks and offers a choice of actions between them. Use `recordingPlanSchema`, `AmericanoRecordingPlan` and `dist/americano-recording.v1.8.schema.json`. The menu and the saved recording have separate formats and approvals. Read the [migration notes](../../docs/architecture/data-contracts.md#recording-menus-in-18) and [try a replay](../../docs/testing/record-replay.md).

The [dependency example](examples/espresso-dependencies.v1.json) checks the home page before an expected 404. The shared fixtures pass through the Go plan reader and the TypeScript validators. See [CLI limits and migration notes](../../docs/architecture/data-contracts.md) and the [cross-language test](../../engine/contract_test.go) before changing a schema or hash.
