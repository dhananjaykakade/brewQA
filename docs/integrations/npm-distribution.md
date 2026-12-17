# Native packages and npm launcher

[Build and try the private distribution](../../packages/npm/README.md) from a reviewed checkout. The [Go version constant](../../engine/internal/buildinfo/version.go) sets the CLI version, all seven package versions and all six optional dependency pins. The root workspace stays at 0.0.0. Package manifests are generated outside workspace resolution.

## Local results on 16 December 2026

BrewQA 0.1.0-dev was built on Windows x64 with Go 1.26.12 and CGO disabled. All six binaries passed Go build metadata checks. The seven tarballs were inspected for file names, modes, package metadata and agreement with the standalone bytes or launcher sources.

| Node target  | Go target     | Proposed optional dependency | Execution evidence                          |
| ------------ | ------------- | ---------------------------- | ------------------------------------------- |
| win32 x64    | windows/amd64 | `@brewqa/win32-x64`          | Windows x64, Node 24.22.1, npm 9.9.4        |
| win32 arm64  | windows/arm64 | `@brewqa/win32-arm64`        | Cross-built only                            |
| linux x64    | linux/amd64   | `@brewqa/linux-x64`          | Ubuntu under WSL, Node 24.22.1, npm 11.19.1 |
| linux arm64  | linux/arm64   | `@brewqa/linux-arm64`        | Cross-built only                            |
| darwin x64   | darwin/amd64  | `@brewqa/darwin-x64`         | Cross-built only                            |
| darwin arm64 | darwin/arm64  | `@brewqa/darwin-arm64`       | Cross-built only                            |

The [offline installation check](../../scripts/check-npm.mjs) verifies the 13 SHA-256 entries and compares all six launcher pins and hashes to the local build. It uses a fresh npm cache and disables lifecycle scripts. It invokes the installed command, checks discovery with spaces and an ampersand in the path, initializes MCP over stdio and exercises exit codes 0, 1 and 2. [Unit tests](../../packages/npm/launcher.test.mjs) cover other exit statuses, invalid metadata, links and unsupported targets.

## Runtime behavior

The launcher selects the current Node process platform and architecture. The installed native package must declare the expected name, exact version, OS and CPU. Its only payload is `bin/brewqa` or `bin/brewqa.exe`. Before each launch BrewQA checks that the executable is a regular file and compares its SHA-256 with the digest pinned in the launcher. There is no download, PATH search for BrewQA or fallback build. A trusted launcher and protected installation directory are essential. Anyone able to replace both the launcher and the binary can also replace their checksums.

Arguments and stdio go directly to the native process. The launcher relays SIGINT, SIGTERM and SIGHUP and preserves native exit codes. Linux tests signalled the launcher during a loopback request and verified the native `CANCELLED` result for all three signals. SIGTERM also stopped an idle MCP server while the client kept stdin open. Windows uses different termination semantics. The Windows checks exercised relay logic and exit codes. A forced process termination can bypass cleanup.

Launch errors go to stderr with exit code 2. For an unsupported target, check `node -p "process.platform + ' ' + process.arch"` against the table. For a missing optional dependency, install both matching local tarballs. For a version, permission or checksum error, rebuild from reviewed source and reinstall into a clean directory. Never work around an integrity error by replacing the expected digest.

## Release gates

On 16 December 2026, unauthenticated public registry lookups for [brewqa](https://registry.npmjs.org/brewqa) and the six proposed packages above all returned HTTP 404. [npm scopes](https://docs.npmjs.com/about-scopes/) can contain private packages. The public result proves neither availability nor control. A maintainer must confirm the approved publishing identity, scope and package rights through [npm ownership and access records](https://docs.npmjs.com/cli/v11/commands/npm-owner/).

N1 remains open for ownership verification. The owner deferred F5, covering license and disclosure decisions. Complete those decisions, review notices and verify the remaining targets before a [separately authorized release](../release/release-process.md). There is no publishing job.
