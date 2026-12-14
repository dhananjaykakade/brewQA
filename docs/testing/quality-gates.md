# Quality gates

1. Run `pnpm verify` after a frozen install. This covers the repository, secret patterns, formatting, lint, type checking, tests, schema, Go checks and production build.
2. Review `git status --short`, `git diff`, `git diff --cached` and both `git diff --check` variants. Confirm no run data, credentials or unrelated files enter the commit.
3. Use the work-branch and commit-message hooks. A clean worktree and a verified HEAD are required for a push.
4. Require **Verify (ubuntu-latest)**, **Verify (windows-latest)** and **Secrets and dependencies** on main once the workflows have run. CI installs from the lockfile and runs Gitleaks with redaction, govulncheck including tests and a high-severity pnpm audit.

A configured workflow is distinct from a passing run. Confirm the actual job names and results on the target repository before enabling required checks. Require a PR, block force pushes and branch deletion, and restrict bypass where available. A pending or unavailable scan is unresolved. No workflow publishes artifacts.
