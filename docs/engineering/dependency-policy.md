# Dependency policy

The [source guide](third-party-sources.md) maps the current direct dependencies, local UI adaptations and external tools to their upstream projects. Check it against the manifests when updating a version.

Prefer the runtime or standard library. For each new dependency, verify publisher, upstream repository, release history, license, platform support and maintenance status. Review install scripts and transitive dependencies. Explain the feature gained and how to remove or replace the dependency.

Pin direct npm versions exactly. Keep one pnpm lockfile and commit it with the manifests. Workspace links use `workspace:*`. Use the pinned pnpm version and a frozen install in CI. Only the reviewed root prepare script sets up Husky locally. Leave dependency lifecycle scripts unapproved unless a maintainer reviews a concrete need.

The workspace resolves ESLint's minimatch 10 requests to 11.0.10 because the affected versions in [GHSA-c859-jr93-m5j4](https://github.com/advisories/GHSA-c859-jr93-m5j4) include 10.x. Recheck ESLint, its configuration loader and staged linting on updates. Remove the override when all requesting packages support a patched version directly.

Keep one Go module and add checksums when external Go dependencies first appear. Pin GitHub Actions to reviewed full commit hashes. Review Dependabot updates in a work branch, with CI. Recheck release tooling separately from runtime dependencies.

Treat unresolved audits and unreachable vulnerability databases as open issues. A maintainer should record affected versions, mitigation, rationale and review date for any exception. No release may rely on an undocumented exception.
