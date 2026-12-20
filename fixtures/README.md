# Fixture conventions

The [security examples](../docs/testing/security-review.md) run without a server. `node fixtures/security/observe.mjs` reproduces the numeric control summary in memory. The separate `audit.json` contains one invented high-severity finding to exercise the review path. Neither file describes a real application.

The [greeting journey](../engine/README.md#test-a-chromium-interaction) uses one shared HTML page and two scripts. `node fixtures/browser/serve.mjs buggy` produces a required `greeting` failure on step 3. Stop it and switch to `node fixtures/browser/serve.mjs clean` for the passing control. Stop the loopback server with Ctrl+C. No test account or database is needed.

Use the same server for the [coffee order](../docs/testing/rendered-workflows.md). The buggy options page shows an error when milk is selected. Both variants show the expected drink and return HTTP 200. The 1.7 workflow must catch the visible error and pass after switching to clean.

For the [recording exercise](../docs/testing/record-replay.md), record milk before decaf on `clean`. Restart with `node fixtures/browser/serve.mjs changed`. Only the milk label changes. Replay should stop on step 2 with `REPLAY_TARGET_CHANGED`. Restore `clean` and retest the saved run with the same recording.

The current JSON sample lives with the shared contract. For future app fixtures, pair a clean baseline and a single seeded defect in separate `clean/` and `buggy/` directories. Record the expected check ID, coverage, verdict and cleanup instructions alongside each pair. Use disposable synthetic identities and no real payments. See the [test strategy](../docs/testing/testing-strategy.md).
