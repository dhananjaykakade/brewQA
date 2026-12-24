# Review security evidence locally

Use `brewqa security` to answer a specific question about files or test results you already have. For example, did a second test user get a success response when reading the owner's private receipt? You can try the whole review with invented data. You need no customer account, production address or API key.

## Try three outcomes

From the repository root, build the [development CLI](../../engine/README.md). On Windows add `.exe` to the output and executable paths.

```sh
go -C engine build -o ./bin/brewqa ./cmd/brewqa
./engine/bin/brewqa security --root fixtures/security --source observe.mjs --controls controls.json --limit 2
```

1. **CHECKED** means the requested comparisons completed without a warning. File 1 is the example source. File 2 records two values passed separately to SQLite, a private receipt available only to its owner by response status, and the third request blocked until reset. The bundle, inventory and advisory report remain unchecked.
2. **REVIEW** means a person should investigate. Run the next command. The [invented advisory](../../fixtures/security/audit.json) reports one high-severity package finding. The command suggests reviewing the original report privately, testing an update and checking a fresh report. The example makes no claim about BrewQA's dependencies.
3. **INCOMPLETE** means the requested evidence could not be evaluated fully. In the last command we deliberately leave out the expected allowance. The query and access results remain visible. Add `--limit 2` and repeat to resolve this example.

```sh
./engine/bin/brewqa security --root fixtures/security --audit audit.json
./engine/bin/brewqa security --root fixtures/security --controls controls.json
```

The native exit codes are 0, 3 and 2 respectively. An incomplete review keeps any warnings and exits 2. An invalid request also exits 2 and gives a fixed error code. `--json` returns the same evidence in `security.checks`, with `file`, `area`, `status` and `evidence`. Warnings and gaps include `severity`, `fix` and `verify`. `unchecked` lists categories you did not select. Match file numbers to file flags from left to right, starting at 1. Do not count `--root`, `--limit`, `--access` or `--json`.

**CHECKED is limited to the supplied evidence.** A complete example, an old report or an invented observation cannot establish that a deployed app is safe. The command cannot authenticate the origin, age or build identity of these files.

## How much did we check?

The first security review above evaluates **2 of 5 categories**. One is the example source file. The other is a set of observations about a database query, access to a receipt and a request limit. Those three observations count together as one category. The remaining three are a browser asset, a dependency list and an audit report.

Try the same three categories as the [Get Invoice and Evolve AI form checks](../../projects/README.md#security-evidence-for-two-forms) using the files in this repository. This exercise demonstrates the count with local examples.

```sh
./engine/bin/brewqa security --root . --source fixtures/security/observe.mjs --bundle fixtures/browser/clean/greeting.js --manifest package.json
```

Expect `3 of 5 security evidence categories`, with the audit and controls still missing. Declaring a dependency in `package.json` tells you it was requested. The advisory report answers a different question about known issues. Only use reports and observations for the build under review.

Each category counts once, even if you select several files. One unreadable file keeps that category incomplete. A warning can occur in a completed or incomplete category. For example, a missing owner response leaves the comparison incomplete while another user's unexpected success still needs investigation. Always read the warnings, even at **5 of 5**.

With `--json`, read `security.coverage` or `readiness.securityCoverage`. Both return the same counts for the same inputs.

| Field          | Meaning                                                                                     |
| -------------- | ------------------------------------------------------------------------------------------- |
| `total`        | The five supported evidence categories.                                                     |
| `evaluated`    | All requested comparisons in these categories finished, including any that raised warnings. |
| `incomplete`   | A selected file or comparison could not be evaluated fully.                                 |
| `notRequested` | No file was selected for that category. The security report lists these in `unchecked`.     |
| `withWarnings` | Categories with one or more warnings. This can overlap `evaluated` and `incomplete`.        |

`evaluated`, `incomplete` and `notRequested` add up to five. The terminal combines `incomplete` and `notRequested` under **missing or incomplete**. This measures the evidence provided for a particular review. It cannot measure the percentage of an application that is secure.

## Choose the files

For a second example, review two existing files in this checkout. The inventory gives counts. An advisory review requires its own report.

```sh
./engine/bin/brewqa security --root . --bundle fixtures/browser/clean/greeting.js --manifest package.json --json
```

| Option       | What it checks                                                                                                                      | What remains unknown                                                         |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `--source`   | A named source file for private key markers, some service credential formats and long quoted credential assignments                 | Other files, history, computed values and whether a match is real            |
| `--bundle`   | The same warning signs in a named browser JS, MJS, CSS or HTML file                                                                 | Other chunks, source maps, runtime responses and what was deployed           |
| `--manifest` | Regular, development, optional and peer entries in one `package.json`                                                               | Installed versions, duplicates across sections and indirect dependencies     |
| `--audit`    | A saved npm audit v2 report or a [pnpm summary](#check-a-pnpm-lockfile-offline). The item count must agree with the reported total. | Freshness, affected code paths and whether it belongs to a selected manifest |
| `--controls` | One [isolated test summary](../../fixtures/security/controls.json) with the fields below                                            | Other operations, users, infrastructure and production configuration         |

Only the first line matching each warning family is reported per file. Review that file privately. A sample string may trigger a warning. If a real private value reached a public file, revoke or rotate it, remove it from the client, rebuild and review the corrected output. Never put the value into an issue. See the [privacy guide](../security/secrets-and-privacy.md).

Choose one local root and 1–16 individual files beneath it. You may repeat every file flag except `--controls`. Use relative paths without wildcards, links, parent steps or hidden components. A bundle may use `.next/static/`. The [allowed extensions](../../engine/internal/security/review.go) include common web sources, Go, Python, Java, Ruby and PHP. Paths are limited to 512 bytes and 32 components. Select nonempty UTF-8 text up to 2 MiB per file and 8 MiB overall. Keep files stable during the cooperative ten-second inspection. Duplicate keys, excessive JSON depth and trailing documents are rejected.

The CLI never runs the selected code, opens an app, executes a package manager, contacts a registry or saves a report. Producing an [npm audit report](https://docs.npmjs.com/cli/v11/commands/npm-audit/) separately can send dependency information to the configured registry. Only use reports from a process approved for that project.

## Check a pnpm lockfile offline

A lockfile lists the versions chosen for a project. A security advisory describes a known issue in a published package. The comparison below checks the whole lockfile, including tools used during development. It cannot say which packages reached production.

Start with a private local folder that holds a copy of **one approved** `pnpm-lock.yaml` in format 9.0. Use a clean folder outside the repository, with no scanner overrides. Record the project revision and advisory snapshot date separately. The [OSV-Scanner offline guide](https://google.github.io/osv-scanner/usage/offline-mode/) explains how to prepare its public npm database. The scanner is a separate tool. The example was tested with [version 2.8.1](https://github.com/google/osv-scanner/releases/tag/v2.8.1).

From that private folder, save a complete [lockfile report](https://google.github.io/osv-scanner/usage/scan-source). Use a new output name or directory for a new run. Keep the report private because it includes package names and advisory details.

```sh
osv-scanner scan source --offline --all-packages --lockfile=pnpm-lock.yaml --format=json --output-file=osv.json
```

Inspect the result before continuing. OSV-Scanner can return 1 when it finds matches. Stop on a tool error, partial comparison or unavailable database. Never reuse an older file after a failed run.

From the BrewQA checkout with its existing Node dependencies installed, substitute your absolute private directory for `/private/check`. Run the second command only when the first succeeds. Save the summary as UTF-8.

```sh
node projects/pnpm-audit.mjs --root /private/check > /private/check/audit-summary.json
./engine/bin/brewqa security --root /private/check --audit audit-summary.json
```

The [local importer](../../projects/pnpm-audit.mjs) reads only two regular files in that directory. It accepts a lockfile up to 2 MiB and a single OSV JSON report up to 8 MiB. Each npm name and version must match exactly once. A missing version, an extra result or a mismatch between advisories and groups stops the import. This checks consistency. Only use evidence you trust from the intended build.

The [small summary](../../fixtures/security/pnpm-summary.json) carries the format number, total versions, affected versions and one rating per affected version. For example, two advisories on one version count once at the highest available score. The importer uses the [CVSS severity bands](https://www.first.org/cvss/specification-document), labels medium scores `moderate` and records zero as `info`. A version without any score stays `unrated` and still needs review. High and critical findings block release. Keep the original report for a developer to check affected code paths and plan compatible updates.

## Try a complete review with a blocker

This invented example supplies all five categories. One administrator-only action succeeds for the administrator, refuses a regular member and refuses a signed-out visitor. A high dependency rating still blocks release. Use these fixtures only for the tutorial.

```sh
./engine/bin/brewqa readiness --root . --source fixtures/security/observe.mjs --bundle fixtures/browser/clean/greeting.js --manifest package.json --audit fixtures/security/pnpm-summary.json --controls fixtures/security/admin-controls.json --access admin --limit 2
```

Expect `NOT READY` with exit 1 and five evaluated categories. Change `readiness` to `security` to see `REVIEW` with exit 3. Removing `--access admin` leaves the access comparison incomplete because the default asks about ownership.

## Read the control evidence

Run `node fixtures/security/observe.mjs` separately to reproduce [the example](../../fixtures/security/observe.mjs). It uses an in-memory SQLite database and local functions to simulate access and a clock. It prints only numbers grouped by fixed field names. There is no server, permanent database or cleanup step. The CLI just reads the supplied JSON.

For another project, ask its maintainer for a version 1 summary from an isolated test build using invented records. Confirm the expected behavior independently. Each section describes one operation. Omitted sections stay incomplete. Exclude raw SQL, names, URLs, account identifiers, tokens, bodies and logs.

| Section         | What the maintainer records                                                                                                                                                                                                                                               | What the comparison means                                                                                                                                                                            |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `query`         | `samples` counts calls. `distinctInputs` counts different invented values. `boundSamples` counts calls with the value supplied separately. `distinctTemplates` counts different statement texts. `literalOccurrences` counts appearances of invented values in that text. | Use at least two distinct inputs to the same operation. Expect one statement template, every value bound separately and zero literal occurrences. A mismatch warrants inspecting the implementation. |
| `authorization` | Record the response status for the same private test record as `owner`, `other` and `anonymous`.                                                                                                                                                                          | Expect 200 for the owner, 403 or 404 for another user, and 401 or 403 when signed out. A success response for another identity needs review. Check access to the actual contents separately.         |
| `rateLimit`     | `statuses` lists the first allowance plus one call in a single window. `afterReset` is the next response after advancing the local clock.                                                                                                                                 | Supply the intended allowance with `--limit` from 1 to 100. Expect 200 through the allowance, 429 on the extra call and 200 after reset. Use a simulated counter without traffic to a live site.     |

Owner access is the default. Set `--access owner` explicitly to request the same comparison. For an administrator-only operation, choose `--access admin` and supply [the three corresponding statuses](../../fixtures/security/admin-controls.json) under `admin`, `member` and `anonymous`. Expect 200, 403 or 404, and 401 or 403 respectively. Verify the operation and identities separately. An administrator role check leaves ownership and access between organizations untested.

For a PostgreSQL read, the [query example](../../projects/query-evidence.mjs) reduces observations from two successful test calls to five numbers. For each call, pass the invented string, statement and separate parameter array from the same driver event. The helper matches numbered parameter positions. It does not parse SQL or inspect stored procedures. Use distinct test values, verify returned records separately and discard the inputs.

A redirect, server error or missing observation cannot demonstrate protection. If the owner gets a server error while another user gets a success response, the report keeps both the incomplete comparison and the high-priority warning. See the [control tests](../../engine/internal/security/evidence_test.go) for examples. A different access policy or throttle needs a separate test. This review does not assess application configuration, prove every database query safe or replace an independent security and production-readiness assessment.
