# Coding standards

## Go

Use gofmt and standard package names. Wrap errors with operation context, preserve causes and handle cleanup failures. Pass contexts explicitly. Establish deadlines and ownership before starting work. Bound queues and goroutines. Prefer small concrete APIs until multiple implementations exist.

## TypeScript and JavaScript

Use ESM, strict type checking and explicit boundary validation. Narrow unknown data before use. Let TypeScript infer local types. Name components in PascalCase, values in camelCase and scripts in kebab-case. Order imports using the workspace ESLint rule. Avoid unused declarations, unexplained constants and duplicated parsing logic.

## Changes

Keep the diff proportional to the problem. Add a focused failure case before fixing a regression. Give new permissions and dependencies a rationale. Update example data and cross-language checks together. Run `pnpm format:check` and `pnpm verify` before review.
