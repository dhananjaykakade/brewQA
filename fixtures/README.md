# Fixture conventions

The [greeting journey](../engine/README.md#test-a-chromium-interaction) uses one shared HTML page and two scripts. `node fixtures/browser/serve.mjs buggy` produces a required `greeting` failure on step 3. Stop it and switch to `node fixtures/browser/serve.mjs clean` for the passing control. Stop the loopback server with Ctrl+C. No test account or database is needed.

The current JSON sample lives with the shared contract. For future app fixtures, pair a clean baseline and a single seeded defect in separate `clean/` and `buggy/` directories. Record the expected check ID, coverage, verdict and cleanup instructions alongside each pair. Use disposable synthetic identities and no real payments. See the [test strategy](../docs/testing/testing-strategy.md).
