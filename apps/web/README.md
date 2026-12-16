# BrewQA on the web

This Next.js App Router site provides an interactive greeting demo, a comparison of two receipt screenshots, local setup instructions and a viewer for saved summaries. The three pages pre-render at build time. The site never starts the CLI, visits the target in a plan or accepts uploaded reports.

## Dependencies and privacy

The viewer uses the [Zod](https://github.com/colinhacks/zod) 4.6.7 schema validator already pinned in the contracts workspace (MIT, no new transitive dependencies or lifecycle scripts). It rejects unknown fields, verifies the summary digest using Web Crypto and renders only typed fields. Keep the schema and [evidence writer](../../engine/internal/evidence/store.go) in sync. Removing the viewer removes the web package's need for Zod.

The cup uses a local adaptation of Aceternity UI's [3D Card Effect](https://ui.aceternity.com/components/3d-card-effect) and [dot background](https://ui.aceternity.com/components/grid-and-dot-backgrounds). The [Compare](https://ui.aceternity.com/components/compare) adaptation uses CSS clipping and a native range input over local captures of the clean and buggy [receipt fixture](../../fixtures/browser/receipt.html). It supports touch, tapping and keyboard input. The tilt respects reduced motion. No extra runtime packages or lifecycle scripts are required.

The [DM Sans](https://fonts.google.com/specimen/DM+Sans) variable Latin font, version 17 from Google Fonts, is served locally with its [upstream notice](public/DM-Sans-OFL.txt). The system font stack works without it. There are no analytics, remote fonts or third-party scripts.

## Local development

Use Node 24 and pnpm 10.15.1. From the repository root run `pnpm install --frozen-lockfile`, then `pnpm dev`. Open [the homepage](http://127.0.0.1:3000). Run `pnpm --filter @brewqa/web test` for summary checks or `pnpm verify` for the whole repository.

Next.js 16.5 generates unused route-handler imports in the development validator for this site with no route handlers. TypeScript excludes that one generated file. Strict checks still cover app code and the production validator.

## Vercel

Import the Git repository and use **apps/web** as the project root. Enable source files outside the root so pnpm sees the workspace, shared TypeScript configuration, lockfile and plan fixtures. Use the Next.js preset, Node 24.x and the default output directory. [vercel.json](vercel.json) supplies a frozen install and the web-only build. Select `main` for production after review. The GitHub default branch may differ.

No environment variables, API tokens, database, browser binaries or Go toolchain are needed. Keep the root workspace pinned to the reviewed pnpm version. Review [Vercel plan eligibility](https://vercel.com/docs/plans/hobby) and usage in the destination team before enabling production. Hobby is for personal non-commercial use. A commercial deployment needs an eligible plan. No hosting entitlement is assumed.

Before promoting a preview, check `/`, `/docs` and `/reports` on a phone and desktop. Open the sample, then try a damaged copy. Inspect the network panel to confirm that selecting a file creates no request. Use only non-sensitive identifiers. Report bytes stay in memory until cleared or the page is closed. The checksum cannot authenticate a source.
