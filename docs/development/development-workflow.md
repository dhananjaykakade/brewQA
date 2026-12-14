# Development workflow

Keep main stable. Use `feat/name`, `fix/name`, `docs/name`, `refactor/name`, `test/name` or `chore/name` with a lowercase hyphenated slug. Start from the reviewed base. Check for remote history before reconciling an initial branch.

Use a subject such as `chore(repo): configure verification`. Allowed types are feat, fix, docs, refactor, test, chore, ci and build. A scope and a breaking-change marker are optional. Use a matching PR title. For example, a branch named `feat/local-discovery` can use `feat(local-discovery): add local discovery support`. Editing the PR triggers a fresh validation with the updated title. A manual rerun of a failed job can still see the previous title.

| Gate           | Checks                                                                                   |
| -------------- | ---------------------------------------------------------------------------------------- |
| Pre-commit     | Branch name, staged secret and whitespace checks, then staged Prettier, ESLint and gofmt |
| Commit message | Conventional subject                                                                     |
| Pre-push       | Ref and clean-worktree checks, then full local verification                              |
| Pull request   | Independent Windows and Linux checks plus dependency and history scans                   |

Inspect each staged hunk. Keep binary source documents intentional. For the first import, confirm the remote base branch exists before opening a PR. An empty remote needs an owner-authorized base branch. Do not seed main by pushing the development branch to it. Do not overwrite history or bypass checks.
