# Local project regression checks

These four checks use operator-selected local inputs. They let you confirm that BrewQA recognizes the correct outcome and also catches a known bad outcome. They work without a live site, a test account or a database. No customer checkout, compiled bundle or run evidence is committed here.

| Profile   | What runs                                                                       | Expected result                                                                                                                                              | Control that must fail                                                                |
| --------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------- |
| `invoice` | Two inert fragments extracted from the built Get Invoice landing page           | The heading matches and the pause checkbox switches on                                                                                                       | Expecting it to remain off fails on the final step                                    |
| `editor`  | Get Invoice's actual `InvoiceFields` component in a synthetic React form        | One line has 26 visible controls. Adding a line gives 32. Removing it restores 26. The first description survives both changes. Eleven controls stay hidden. | Expecting one line after adding another fails on the final step                       |
| `exam`    | The Evolve AI exam app's compiled local entry module mounted in a minimal shell | The access error route displays the expected alert                                                                                                           | A missing route returns HTTP 200 in the shell but triggers a console error in the app |
| `form`    | An anonymous reconstruction of native controls from one literal TSX form        | Visible and required counts match your independent expectations and labels pass the audit                                                                    | Adding one unlabeled field triggers exactly one missing-label finding                 |

The [CLI field inventory](../docs/testing/form-discovery.md) is available independently of these developer checks.

## Before you run

Use the [BrewQA development setup](../README.md) with a supported Chrome, Chromium or Edge installation. Run from the BrewQA root. Choose a trusted local source tree and review the selected files. Use only builds prepared for local testing without production credentials or customer data. The exam and editor profiles execute the chosen JavaScript in a fresh, restricted browser. Do not use this as a sandbox for untrusted code.

The commands below preview the requested checks. Use absolute directory paths. The root for the exam profile is the Vite frontend package inside the workspace.

```sh
pnpm test:projects --profile invoice --root /path/to/get-invoice --browser chrome
pnpm test:projects --profile exam --root /path/to/evolve/Evolve-Exam --browser chrome
pnpm test:projects --profile form --root /path/to/next-app --source app/apply/page.tsx --fields 6 --required 3 --browser chrome
```

After reviewing the requested actions and inputs, repeat **the same command** with `--approve REVIEWED_SHA256`. Replace the placeholder with the preview's digest. Confirm the expected counts independently. A changed file, browser, root, expectation or task changes the digest. To cancel, do not approve.

The runner builds the local BrewQA CLI, runs bounded discovery on the chosen root and uses a temporary directory for its plan. It binds an ephemeral IPv4 loopback port and serves only the selected in-memory pages and optional module. The plan must match the approved checks with that origin before the CLI receives its own reviewed hash. No app server, package script, login, form submission, screenshot or report upload is requested. The server and temporary run directory are closed on success and on ordinary errors.

Each plan includes a required negative control. The inner report must be `NOT READY` for exactly that expected reason. The outer command exits successfully only if the normal cases pass, the field counts match and the control fails as intended. Missing browsers, unexpected errors, extra omitted fields and changed pages fail the regression run. Review why a check changed before updating an expectation.

## Prepare the editor fixture

This optional test uses the local Get Invoice component, its existing dependencies and the [fixture entry](invoice-editor.mjs). The entry attaches test identifiers, supplies synthetic state and prevents submission. Build the fixture separately after reviewing the checkout. The example uses an existing esbuild CLI (tested with 0.25.1) as a standalone compiler. BrewQA adds no package or lifecycle script for it. The other three profiles do not require esbuild.

From a shell with `BREWQA` and `INVOICE` pointing to the two absolute checkout directories and `ESBUILD` pointing to the reviewed binary, run the following. Output goes to BrewQA's ignored local directory. Rebuild when the component or dependencies change.

```sh
cd "$INVOICE"
"$ESBUILD" --bundle --platform=browser --minify --jsx=automatic --loader=js --tsconfig-raw='{}' --legal-comments=none --outfile="$BREWQA/.brewqa/project-bundles/invoice-editor.js" < "$BREWQA/projects/invoice-editor.mjs"
cd "$BREWQA"
pnpm test:projects --profile editor --root "$INVOICE" --bundle "$BREWQA/.brewqa/project-bundles" --browser chrome
```

On Windows the equivalent build from the Get Invoice checkout uses PowerShell variables containing the same paths.

```powershell
Get-Content -Raw -LiteralPath "$BREWQA/projects/invoice-editor.mjs" | & $ESBUILD --bundle --platform=browser --minify --jsx=automatic --loader=js '--tsconfig-raw={}' --legal-comments=none "--outfile=$BREWQA/.brewqa/project-bundles/invoice-editor.js"
```

## Scope and limits

- The landing-page check reads `.next/server/app/index.html` and selects the expected heading and checkbox structure. It does not load the rest of Next.js. The editor uses the supplied bundle. The digest identifies the selected bytes. Verify build provenance separately.
- The exam check reads `dist/index.html` and one referenced `/assets/*.js` entry. It omits external scripts and styles. A fixed observer gives the existing alert a test identifier. The negative check detects a console error on the missing route. It does not establish the text of the missing page.
- The form check expects a Next.js app with a discoverable home page. Supply one relative TSX path under `app`, `src`, `pages` or `components`. BrewQA's existing TypeScript parser reads the file without importing it. Only native form structure and selected literal attributes are reconstructed. Real labels, identifiers, values, handlers, options and styles are not served. Custom components and CSS visibility cannot be verified this way. Use an approved rendered audit for runtime behavior.
- The HTML and TSX inputs are limited to 256 KiB each and a bundle to 2 MiB. Linked input files and directories below the root are refused. Keep checkouts stable during review. Do not point checks at production or treat a passing sample as release approval.

## Local verification record

On 17 December 2026 all four profiles passed on Windows with Chrome. An independent, offline browser check matched the private form's total and required field counts. The editor's collapsed sections stayed untested because the approved click action does not support a native summary control. The development runner now tolerates same-URL history initialization by a router. It still blocks frame changes and unapproved URL changes.

CI uses synthetic fixtures for protocol, scope, privacy and failure tests. The external profiles are deliberately opt-in. No check here demonstrates authenticated access, invoice creation, exam submission, server behavior, security controls or production readiness.
