# BrewQA on the web

This Next.js App Router site pre-renders eight pages at build time. It never starts the CLI, visits the target in a plan or accepts uploaded reports. See the [design guide](DESIGN.md) for shared layout, typography and interaction choices.

| Page                                            | What to try                                                                             |
| ----------------------------------------------- | --------------------------------------------------------------------------------------- |
| [Home](app/page.tsx)                            | Change a sample page check, replay the greeting fix and compare two receipts.           |
| [Testing dashboard](app/dashboard/page.tsx)     | Pick a question, compare two sample outcomes and copy the steps for a local check.      |
| [Examples](app/examples/page.tsx)               | Copy a Node.js test, review a two-page plan, save a local report and retest a change.   |
| [Packages](app/packages/page.tsx)               | Verify a trusted private archive and install the test package or the command-line tool. |
| [Guides](app/docs/page.tsx)                     | Set up a checkout and try page, form, browser, API and visual checks.                   |
| [Report viewer](app/reports/page.tsx)           | Inspect a sample or open a summary on this device.                                      |
| [Contributing](app/contributing/page.tsx)       | Follow the [repository workflow](../../CONTRIBUTING.md) or report a confusing step.     |
| [Code of conduct](app/code-of-conduct/page.tsx) | Find the [community standards](../../CODE_OF_CONDUCT.md) and reporting options.         |

The page check matches task IDs in the [plan](../../packages/contracts/examples/espresso-dependencies.v1.json) to the [sample report](app/reports/sample.json). Changing the expectation updates only the displayed outcome and code. Review the generated test before running it on your own machine.

## Testing dashboard

Start the [local site](#local-development), open [Dashboard](http://127.0.0.1:3000/dashboard) and pick what you want to find out. Every example shows the action, what you expected and what appeared.

1. **Can a customer finish an invoice?** Under **User journeys**, choose **Get Invoice**. Two items at $20 come to $36 after 10% off. Try **100.01% off**. The editor stops at the discount warning, after two of three checks. No invoice was saved.
2. **Did the limit work?** Choose **Business rules** and **Over the limit**. This time the warning is exactly what you asked to see. The check passes.
3. **What happens as someone fills a form?** Under **Forms and fields**, choose **Evolve AI**, then **Correct email**. The error count falls from three to one. The sample leaves the password empty and creates no account.
4. **What should I send my team?** Choose **Copy checklist**. Paste it into your own notes and replace the sample steps and expectations with yours. If the browser blocks copying, use the selected text. **Read the guide** opens the setup for that check. Review the exact test and permissions on the test computer.

The [example data](app/dashboard/checks.ts) includes shortened [local project exercises](../../projects/README.md#local-verification-record) and invented teaching cases. The [dashboard controls](app/dashboard/planner.tsx) keep a public choice such as [the exam error](http://127.0.0.1:3000/dashboard#workflows/exam/2) in the address after `#`. Back restores the previous choice. The page cannot connect to a project, grant access or start a test. With JavaScript disabled you can still read the nine checklists and follow their guide links.

For actual results, choose **Open a report** and select one original `summary.json` on this computer. Keep the plan, recordings and private evidence in the local workspace. For release decisions, use the [offline review](../../docs/testing/production-readiness.md) and check the remaining questions with a person.

## Connect a project

Choose **Connect a project** on the dashboard. The [guide](http://127.0.0.1:3000/docs#connect) shows the practice command and how to ask a teammate for a test copy. The site never asks for the private link. The [local runner](../../docs/testing/project-connection.md) shows one real plan on a separate temporary page that also works without JavaScript.

For example, open a review for the two sample pages. Cancel and check that neither page was visited. Repeat with a fresh link, allow the visits and leave saving off. Both checks should pass, including the expected missing page. Check keyboard focus, phone layout, and Back to the previously selected dashboard example.

## Compare a retest

Open [Reports](http://127.0.0.1:3000/reports), choose **Try a failed order**, then **See the fix**. The [illustrative pair](app/reports/coffee.json) uses the public [coffee order](../../packages/contracts/examples/americano-workflow.v1.7.json). It shows how an HTTP 200 response can accompany an order error at step 7. Its IDs, times and durations are sample data.

For a private result, open the original `summary.json`. **How to retest a check** gives you a plain-language request you can review before sharing. The [runner](../../docs/testing/project-connection.md#retest-a-saved-check) handles approval separately. Choose **Compare a retest** and open the saved result. You can also start with a retest and open its parent. **Back to first report** returns to the first file you chose. **Close report** clears both from the viewer.

The [comparison](app/reports/retest.ts) uses the saved run link, plan ID and fingerprint, task count, ordered check names and available expectations. An unrelated or edited file leaves the first result open. A partial pass covers only the repeated checks. The viewer cannot reconstruct the plan, prove authorship or approve a run.

## Dependencies and privacy

The viewer uses the [Zod](https://github.com/colinhacks/zod) 4.6.7 schema validator already pinned in the contracts workspace (MIT, no new transitive dependencies or lifecycle scripts). It rejects unknown fields, verifies the summary digest using Web Crypto and renders only typed fields. Keep the schema and [evidence writer](../../engine/internal/evidence/store.go) in sync. Removing the viewer removes the web package's need for Zod.

The [business rules guide](../../docs/testing/business-rules.md) uses the shared 1.6 group size plan. The viewer accepts its version 1 reports, shows expected and actual rule results and explains incomplete steps. Compare a correct rejection with a mismatched reason. Check the mobile reading order and keep the file local.

The [visible results guide](../../docs/testing/rendered-workflows.md) uses the shared 1.7 coffee order. Compare the broken shop’s summary with its linked retest. Both show HTTP 200. Expect three of four results at step 7 on the first visit and all four after the fix. The viewer rejects impossible progress and never reads the plan from disk.

The [recording guide](../../docs/testing/record-replay.md) on `/docs#recording` shows the menu preview, record, review and replay commands. The website never records a visit. The viewer takes a run’s `summary.json`. When the milk label changes, expect one of two results confirmed and an explanation of why replay stopped. Keep `recording.json` in the original project.

The cup uses a local adaptation of Aceternity UI's [3D Card Effect](https://ui.aceternity.com/components/3d-card-effect) and [dot background](https://ui.aceternity.com/components/grid-and-dot-backgrounds). The [Compare](https://ui.aceternity.com/components/compare) adaptation uses CSS clipping and a native range input over local captures of the clean and buggy [receipt fixture](../../fixtures/browser/receipt.html). It supports touch, tapping and keyboard input. The tilt respects reduced motion. No extra runtime packages or lifecycle scripts are required.

The [DM Sans](https://fonts.google.com/specimen/DM+Sans) variable Latin font, version 17 from Google Fonts, is served locally with its [upstream notice](public/DM-Sans-OFL.txt). The system font stack works without it. There are no analytics, remote fonts or third-party scripts.

## Local development

Use Node 24 and pnpm 10.15.1. From the repository root run `pnpm install --frozen-lockfile`, then `pnpm dev`. Open [the homepage](http://127.0.0.1:3000). Run `pnpm --filter @brewqa/web test` for example and summary checks or `pnpm verify` for the whole repository.

Next.js 16.5 generates unused route-handler imports in the development validator for this site with no route handlers. TypeScript excludes that one generated file. Strict checks still cover app code and the production validator.

## Vercel

Import the Git repository and use **apps/web** as the project root. Enable source files outside the root so pnpm sees the workspace, shared TypeScript configuration, lockfile and plan fixtures. Use the Next.js preset, Node 24.x and the default output directory. [vercel.json](vercel.json) supplies a frozen install and the web-only build. Select `main` for production after review. The GitHub default branch may differ.

No manual environment settings, API tokens, database, browser binaries or Go toolchain are needed. When Vercel supplies the [preview environment and Git commit ID](https://vercel.com/docs/environment-variables/system-environment-variables), [file links](app/components/links.ts) open that revision so reviewers can read a new guide before it merges. Production, local builds and previews without a valid ID link to `main`.

Keep the root workspace pinned to the reviewed pnpm version. Review [Vercel plan eligibility](https://vercel.com/docs/plans/hobby) and usage in the destination team before enabling production. Hobby is for personal non-commercial use. A commercial deployment needs an eligible plan. No hosting entitlement is assumed.

Before promoting a preview, check all eight routes on a phone and desktop. Follow the [dashboard exercise](#testing-dashboard) with a keyboard, try the manual copy fallback and use Back from a guide. Try both expected responses in `/examples`, copy the code and check the matching assertion. Follow the package and community links. Open the sample report, then try a damaged copy. Inspect the network panel to confirm that selecting a file creates no request. Use only non-sensitive identifiers. Report bytes stay in memory until cleared or the page is closed. The checksum cannot authenticate a source.
