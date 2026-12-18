# Build, start and check a local app

The [Americano 1.3 example](../../packages/contracts/examples/americano-app.v1.3.json) checks a small menu service. It builds a module from a menu file and starts a Node server on `127.0.0.1:4174`. Anonymous access must fail with 401. A disposable account signs in, promotes decaf to the top of the menu, reads the change back and signs out. A final anonymous GET must return 401.

If you tried an earlier version, use the example plan from the same checkout as the build and server scripts. Even adding a comment changes a file's fingerprint. Review both scripts and preview the example again before starting a fresh run.

Use a trusted, disposable checkout. Review [the build](../../fixtures/app/build.mjs), [server](../../fixtures/app/server.mjs), [identity setup](../../fixtures/app/identity.mjs) and their dependencies before executing anything. Approved programs run with your OS permissions. Review possible writes and network access, including imported code. The runner does not sandbox Node. Never use production credentials, personal data or a live payment service.

## Run the fixture

Use Node 24 and the [Go toolchain](../../engine/README.md). From the repository root, run these PowerShell commands to build the CLI and preview the plan. Preview checks the script hashes without starting Node or contacting the app.

```powershell
Set-Location engine
go build -trimpath -o ./bin/brewqa.exe ./cmd/brewqa
Set-Location ..
$file = 'packages/contracts/examples/americano-app.v1.3.json'
$node = (Get-Command node -CommandType Application).Source
./engine/bin/brewqa.exe plan --root . --plan $file
```

Review the exact origin, methods, paths, inputs, assertions, command arguments and dependencies. Verify the Node path and the free port. If you approve, paste the reviewed plan digest when prompted. These commands create a random fixture identity in the current shell, write its comparison hash under `fixtures/app/.brewqa/`, and save a local report under `.brewqa/runs/`. Use a fresh shell without existing test variables.

```powershell
$digest = Read-Host 'Reviewed plan SHA-256'
$env:BREWQA_TEST_USER = [guid]::NewGuid().ToString()
$env:BREWQA_TEST_PASSWORD = [guid]::NewGuid().ToString()
try {
  & $node fixtures/app/identity.mjs
  if ($LASTEXITCODE -ne 0) { throw 'Fixture setup failed' }
  ./engine/bin/brewqa.exe test --root . --plan $file --profile americano --target http://127.0.0.1:4174 --approve $digest --node $node --allow-build --allow-start --allow-auth --allow-write --save
} finally {
  Remove-Item Env:BREWQA_TEST_USER, Env:BREWQA_TEST_PASSWORD
}
```

On macOS and Linux, use the same CLI flags with a native binary and an absolute Node path. Set the two environment variables to independently generated throwaway values and run `node fixtures/app/identity.mjs` before testing. Clear both variables after use.

Expect eight passes and a build exit code of 0. The runner stops its app when the job ends. The fixture's generated files stay in its ignored directory. Repeat the setup with a fresh identity for the next run. To repeat the protected read, replace `test` with `retest` and append `--run RUN_ID --only read`. This repeats the build, startup, anonymous check, login, update and read. Select `signed-out` to include logout and the final denial.

## Adapt a plan

Start with the smallest set of tasks you need. A manually started service needs no `start` task. Use `--profile americano` for 1.3. Supply the exact target and new preview hash every time. Keep all literals synthetic and public enough to share in a preview.

| Task    | Extra approval                                 | What a passing result verifies                                                                                                 |
| ------- | ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| build   | `--allow-build --node ABSOLUTE_PATH`           | The reviewed Node entry exited with code 0 within 120 seconds or the shorter deadline.                                         |
| start   | `--allow-start --node ABSOLUTE_PATH`           | The target port was free, the child stayed alive and the readiness GET returned 200 within 30 seconds or the shorter deadline. |
| api     | `--allow-write` for POST, PUT, PATCH or DELETE | The exact status and any listed media type, header and JSON assertions matched. GET and DELETE have no body.                   |
| login   | `--allow-auth`                                 | POST with JSON fields `username` and `password` succeeded and returned the named host-only cookie for path `/`.                |
| logout  | `--allow-auth`                                 | POST sent the selected cookie and the server expired it.                                                                       |
| browser | `--browser NAME`                               | A fresh browser ran the [1.2 interactions](../../engine/README.md#test-a-two-page-journey). The API identity stays separate.   |

### Build and startup

Each command specifies a root-relative `.mjs` file, the lowercase SHA-256 of its exact bytes and an explicit array of up to 16 literal arguments. Compute the entry hash with `(Get-FileHash -Algorithm SHA256 path/to/entry.mjs).Hash.ToLowerInvariant()` or `shasum -a 256 path/to/entry.mjs`. Review line endings. A changed entry needs a new digest in the plan and a new preview. The digest covers only the entry file. Review every imported module, lockfile and build input independently.

The runner feeds the reviewed bytes to the selected Node executable as an ES module on stdin with the entry directory as its working directory. Use relative imports from there. The first user argument is `process.argv[2]`. Use the build tool's programmatic API and let failures set a nonzero exit code. Run the server in the foreground and bind to `process.env.HOST` and `Number(process.env.PORT)`. The environment also includes production `NODE_ENV`, a PATH containing the Node directory and Windows SystemRoot on Windows. Child output is discarded. No shell, package installation or inferred package script is involved.

A build can run alone. If present it must be a prerequisite of every other task. Startup must precede every network task through dependencies. Declare at most one build, start, login and logout. Use at most 16 tasks including four browser tasks. The whole plan has a 210-second budget. Each readiness probe uses at most 500 ms. A busy port blocks startup. A failed build blocks dependent checks. Cancellation, readiness failure and normal completion trigger cleanup of the process group on Unix or job on Windows. Use a dedicated loopback port and avoid daemons that escape their group. Readiness cannot authenticate another process racing to bind a port.

### API checks and sessions

An API request has a five-second maximum. The target must be a single HTTP loopback origin with an explicit port. Use literal paths without queries. Redirects are blocked. POST, PUT and PATCH accept 1 to 16 unique `{name, value}` fields for a flat JSON object. Use booleans, safe integers or short printable ASCII strings. No custom request headers or secret fields. Responses are limited to 1 MiB. Assert a media type without parameters and up to eight headers with one exact value each. A JSON assertion requires a JSON media type and unambiguous keys. Use up to 16 slash-separated pointers such as `/menu/blends/0` with up to eight simple segments. Values compare by type. An error such as `JSON_MISMATCH_2` identifies the second assertion without revealing the response.

Only the login task reads the synthetic identity through the runner. The app receives the values in the approved local login request. Only explicitly dependent API and logout tasks naming that login in `session` receive the in-memory cookie. Login requires one matching nonempty, unexpired, non-Secure cookie. Logout checks expiry and clears local state. An anonymous 401 after logout tests anonymous access. It cannot prove server-side revocation of a captured cookie. This flow supports a single disposable identity without cookie rotation, OAuth, MFA or browser form authentication.

Use [MCP action grants](../integrations/mcp.md#execution-grants) for agent runs. Keep test identity values in the operator-controlled server environment. Never put them in a plan, command arguments, generated client files or a prompt.
