# Private npm packages

From the repository root, use Node.js with npm, pnpm and the [Go toolchain](../../INSTRUCTIONS.md). The [packager](../../engine/cmd/pack/main.go) uses the Go standard library. The [launcher](launcher.mjs) uses Node built-ins. Neither requires install scripts.

```sh
pnpm check:npm
pnpm package:native
```

The first command builds and tests a disposable distribution. The second keeps a new build under `packages/npm/dist/` and prints its absolute path. Each build contains six standalone binaries, six platform tarballs, one launcher tarball, one portable test tarball and `SHA256SUMS`. All generated manifests are private. Keep generated files out of Git.

To check an existing **trusted local build**, run `pnpm check:npm --from "BUILD_DIRECTORY"`. This verifies all 14 digests, installs into disposable projects offline and checks that both packages reject a modified binary. It also exercises a missing optional dependency, checks the TypeScript declarations and runs consumer tests after a clean `npm ci`. The original build stays intact. Rebuild older seven-tarball distributions before using this check.

## Choose one install

| What you need                              | Files from the build                                                                               |
| ------------------------------------------ | -------------------------------------------------------------------------------------------------- |
| JavaScript or TypeScript tests and the CLI | [`@brewqa/test`](TESTING.md) bundles all six targets in `brewqa-test-0.1.0-dev.tgz` (about 41 MB). |
| Only the CLI for one machine               | Use `brewqa-0.1.0-dev.tgz` and the matching platform package below.                                |
| Only the native program                    | Choose the standalone executable for your operating system and CPU.                                |

Both npm options provide the same `brewqa` command. Install just one in a project to avoid a command name collision.

## Try the local command

Use an empty test project with a private `package.json`. Pass the two tarballs from the same build to npm. The examples assume BrewQA 0.1.0-dev. Replace `BUILD_DIRECTORY` with the printed directory.

Windows x64 in PowerShell

```powershell
npm.cmd install --offline --ignore-scripts --no-audit --no-fund --no-save --no-package-lock "BUILD_DIRECTORY\brewqa-0.1.0-dev.tgz" "BUILD_DIRECTORY\brewqa-win32-x64-0.1.0-dev.tgz"
.\node_modules\.bin\brewqa.cmd --version
```

Linux x64

```sh
npm install --offline --ignore-scripts --no-audit --no-fund --no-save --no-package-lock "BUILD_DIRECTORY/brewqa-0.1.0-dev.tgz" "BUILD_DIRECTORY/brewqa-linux-x64-0.1.0-dev.tgz"
./node_modules/.bin/brewqa --version
```

For launch errors, tested platforms and outstanding release decisions see [distribution and verification](../../docs/integrations/npm-distribution.md). The local package names are provisional. There is no public installation command.
