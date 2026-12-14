# Contributing to BrewQA

Discuss new features in a short issue with expected behavior, test data and the smallest reproducible case. Use [private reporting](SECURITY.md) for vulnerabilities. The project license is undecided, so check with maintainers before contributing third-party material.

1. Follow [setup](INSTRUCTIONS.md). Inspect current changes and choose a [work branch](docs/development/development-workflow.md).
2. Make one reviewable change. Include a regression case, update the docs and state any effect on execution scope or privacy.
3. Run `pnpm verify`, inspect unstaged and staged diffs, then run `git diff --cached --check`. Review generated lockfile changes separately.
4. Commit with a subject such as `test(contracts): reject missing deadlines`. Push only the verified work branch. Use the same format for the PR title.
5. Complete the [pull request template](.github/PULL_REQUEST_TEMPLATE.md). Wait for review and every [required check](docs/testing/quality-gates.md). Resolve feedback on the branch before merging.

Do not commit local runs, account data, generated output or editor settings. Never bypass hooks or update main directly.
