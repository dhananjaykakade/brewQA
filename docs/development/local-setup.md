# Local setup

Follow [INSTRUCTIONS.md](../../INSTRUCTIONS.md) for tool versions and Windows commands. Use a work branch in the intended checkout. Confirm the repository root using `git rev-parse --show-toplevel` and inspect `git remote -v` before changing any Git configuration.

A successful setup has a frozen install, local hook path `.husky/_`, a passing `pnpm verify` run and a preview reachable on loopback. The preview should show the same example as the shared JSON fixture without calling its target.

No browser driver, model credentials, hosted database, Vercel account or BrewQA account is needed for the foundation. The [developer tools review](development-tools.md) distinguishes local skills from the separate marketplace plugin.
