# Contributing to BrewQA

Follow the [Code of Conduct](CODE_OF_CONDUCT.md) in issues, reviews and discussions. The project license is undecided, so check with maintainers before contributing third-party material.

## Help without writing code

Read a [sample check](README.md#add-a-check-to-a-javascript-project). If you get stuck, tell us which step was confusing and suggest wording that would help. Search [existing issues](https://github.com/dhananjaykakade/brewQA/issues) first.

- For a bug, include the command or page, your operating system and tool versions, the smallest steps to reproduce it, and the expected and actual results. Use synthetic data and redact local paths and identifiers.
- For a new feature, discuss who needs it, an example input and the expected behavior in an issue before starting work.
- For a suspected vulnerability, use [private reporting](SECURITY.md). Keep sensitive details out of public issues.

## Set up a work branch

Use Git, Node.js 24, pnpm 10.15.1 and Go 1.26.12 or a newer patched release. Read the [setup instructions](INSTRUCTIONS.md), [dependency policy](docs/engineering/dependency-policy.md) and [Git hook checks](docs/development/development-workflow.md) before installing.

If you lack write access, fork BrewQA on GitHub and use your fork’s URL in the first command. In an existing checkout, skip the clone step and inspect `git status`, your branch and `git remote -v` first. Preserve existing work.

```sh
git clone --branch main https://github.com/dhananjaykakade/brewQA.git
cd brewQA
git switch -c docs/report-example
pnpm install --frozen-lockfile
git config --local --get core.hooksPath
```

The last command should print `.husky/_`. Choose a lowercase branch name with a `feat/`, `fix/`, `docs/`, `refactor/`, `test/` or `chore/` prefix.

## Make and test one change

- For the website, run `pnpm dev` and check the affected page with a keyboard and on a phone. Stop the preview before building. Run `pnpm --filter @brewqa/web test` for report viewer tests.
- For changed behavior, add a regression test, cover success and rejection, and update the docs. Run `gofmt` on changed Go files. For plan changes, update the shared example, validation, [Go compatibility test](engine/contract_test.go) and [migration notes](docs/architecture/data-contracts.md) together.
- Keep execution within the [approved scope](docs/architecture/system-overview.md). Use synthetic fixtures. Keep local runs, account data, credentials, generated output and editor settings out of commits.

Run these checks at the repository root. Review lockfile changes separately.

```sh
pnpm verify
git status --short
git diff
git diff --check
```

Stage only the intended files. Inspect `git diff --cached` and run `git diff --cached --check`. Investigate failures before pushing. Never bypass hooks.

## Request review

Use a Conventional Commit subject such as `docs(web): explain the expected 404` and the same format for the pull request title. Confirm `git status --short` is empty after committing. Push only your verified work branch. Never push directly to `main`.

Open a pull request against BrewQA’s `main` branch. Complete the [pull request template](.github/PULL_REQUEST_TEMPLATE.md). Include test results, reasons for skipped checks, effects on scope or privacy, and sanitized screenshots for UI changes. Resolve feedback on the same branch. Wait for review and all [required checks](docs/testing/quality-gates.md) before merging.
