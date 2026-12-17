# Native packages, npm launcher and testing library

[Build and try the private distribution](../../packages/npm/README.md) from a reviewed checkout. The [Go version constant](../../engine/internal/buildinfo/version.go) sets the CLI version, all eight package versions and all six optional dependency pins. The root workspace stays at 0.0.0. Package manifests are generated outside workspace resolution.

## Using an existing test runner

[`@brewqa/test`](../../packages/npm/TESTING.md) adds three promise-based assertions to a Node project. The caller owns test discovery, scheduling and timeouts. A failed assertion rejects the promise with the runner's code and redacted result. The same Go executable validates plan scope and approval for both the library and CLI.

| Design reference                                                                       | Choice for BrewQA                                                                                                                                        |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [Node's test runner](https://nodejs.org/api/test.html)                                 | Run the installed consumer tests with `node --test`. An HTTP check needs only Node and the local package.                                                |
| [Vitest](https://vitest.dev/guide/) and [Jest](https://jestjs.io/docs/getting-started) | Install as a dev dependency, keep the project's existing `test` function and await the same assertion. No global matchers or framework dependencies.     |
| [Playwright's setup](https://playwright.dev/docs/intro)                                | Keep browser setup explicit. BrewQA requires a separately installed, supported system browser for a reviewed browser plan. HTTP checks never launch one. |
| [npm ci](https://docs.npmjs.com/cli/v11/commands/npm-ci/)                              | Install a relative tarball, then reinstall offline with a clean cache and check the lockfile byte for byte. Verify that `--omit=dev` leaves BrewQA out.  |

The portable tarball trades about 41 MB of compressed data for a single relative dependency across all six platforms. The smaller CLI-only option still uses an exact platform pin. Keep a trusted copy of the same archive available for each clean install. A rebuilt archive with a different digest needs review and a new lockfile entry.

## Local results on 17 December 2026

BrewQA 0.1.0-dev was built on Windows x64 with Go 1.26.12 and CGO disabled. All six binaries passed Go build metadata checks. The same portable archive ran on the two x64 hosts below.

| Node target  | Go target     | Proposed optional dependency | Execution evidence                          |
| ------------ | ------------- | ---------------------------- | ------------------------------------------- |
| win32 x64    | windows/amd64 | `@brewqa/win32-x64`          | Windows x64, Node 24.22.1, npm 9.9.4        |
| win32 arm64  | windows/arm64 | `@brewqa/win32-arm64`        | Cross-built only                            |
| linux x64    | linux/amd64   | `@brewqa/linux-x64`          | Ubuntu under WSL, Node 24.22.1, npm 11.19.1 |
| linux arm64  | linux/arm64   | `@brewqa/linux-arm64`        | Cross-built only                            |
| darwin x64   | darwin/amd64  | `@brewqa/darwin-x64`         | Cross-built only                            |
| darwin arm64 | darwin/arm64  | `@brewqa/darwin-arm64`       | Cross-built only                            |

The [offline installation check](../../scripts/check-npm.mjs) verifies all 14 SHA-256 entries and compares the launcher pins and the six bundled executables with the local build. It invokes the installed command, checks paths containing spaces and an ampersand, initializes MCP over stdio and exercises exit codes 0 through 3. [Unit tests](../../packages/npm/launcher.test.mjs) cover input validation, invalid metadata, links and unsupported targets.

The [consumer tests](../../packages/npm/fixtures/consumer.mjs) cover import styles, tampering, cancellation, redaction, redirects, JSON assertions, permissions, changed plans, every verdict and saved retests. A [strict TypeScript fixture](../../packages/npm/fixtures/types.mts) checks valid and rejected calls against the installed declarations.

Additional checks used disposable projects, with no new dependencies in the workspace lockfile.

- A Windows-generated npm lockfile installed offline on Ubuntu with an empty cache and remained byte-for-byte identical. The CLI and all eight consumer tests passed. The full offline check also passed on Linux with Node 22.13.0 and npm 10.9.2.
- Windows passed the same eight tests with pnpm 10.15.1 after `pnpm add --save-dev --offline --ignore-scripts ./brewqa-test-0.1.0-dev.tgz` and a frozen install.
- Vitest 5.1.2, Jest 30.5.2 with [ES modules](https://jestjs.io/docs/ecmascript-modules) and Playwright Test 1.66.0 ran a passing request and a mismatch on Windows. A separate live Chrome check exercised the synthetic receipt, screenshot permission and local evidence.

## Runtime behavior

The launcher selects the current Node process platform and architecture. The installed native package must declare the expected name, exact version, OS and CPU. Its only payload is `bin/brewqa` or `bin/brewqa.exe`. Before each launch BrewQA checks that the executable is a regular file and compares its SHA-256 with the digest pinned in the launcher. There is no download, PATH search for BrewQA or fallback build. A trusted launcher and protected installation directory are essential. Anyone able to replace both the launcher and the binary can also replace their checksums.

Arguments and stdio go directly to the native process. The launcher relays SIGINT, SIGTERM and SIGHUP and preserves native exit codes. Linux tests signalled the launcher during a loopback request and verified the native `CANCELLED` result for all three signals. SIGTERM also stopped an idle MCP server while the client kept stdin open. Windows uses different termination semantics. The Windows checks exercised relay logic and exit codes. A forced process termination can bypass cleanup.

Launch errors go to stderr with exit code 2. For an unsupported target, check `node -p "process.platform + ' ' + process.arch"` against the table. For a missing optional dependency, install both matching local tarballs. For a version, permission or checksum error, rebuild from reviewed source and reinstall into a clean directory. Never work around an integrity error by replacing the expected digest.

## Release gates

On 16 December 2026, unauthenticated public registry lookups for [brewqa](https://registry.npmjs.org/brewqa) and the six proposed packages above all returned HTTP 404. [npm scopes](https://docs.npmjs.com/about-scopes/) can contain private packages. The public result proves neither availability nor control. A maintainer must confirm the approved publishing identity, scope and package rights through [npm ownership and access records](https://docs.npmjs.com/cli/v11/commands/npm-owner/).

N1 remains open for ownership verification. The new `@brewqa/test` name is provisional and was outside those registry lookups. The owner deferred F5, covering license and disclosure decisions. Complete those decisions, confirm rights for every package, review notices and verify the remaining targets before a [separately authorized release](../release/release-process.md). There is no publishing job.
