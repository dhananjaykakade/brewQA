# BrewQA on the web

This Next.js App Router site provides a guided example, local setup instructions and a viewer for saved summaries. The three pages pre-render at build time. The site never starts the CLI, visits the target in a plan or accepts uploaded reports.

## Dependencies and privacy

The viewer uses the [Zod](https://github.com/colinhacks/zod) 4.6.7 schema validator already pinned in the contracts workspace (MIT, no new transitive dependencies or lifecycle scripts). It rejects unknown fields, verifies the summary digest using Web Crypto and renders only typed fields. Keep the schema and [evidence writer](../../engine/internal/evidence/store.go) in sync. Removing the viewer removes the web package's need for Zod.

The product image uses a local adaptation of Aceternity UI's [3D Card Effect](https://ui.aceternity.com/components/3d-card-effect) from the [3d-card registry](https://ui.aceternity.com/registry/3d-card.json). It uses native pointer events and scoped CSS, disables tilt for touch and reduced motion, and needs no additional runtime package. Replace the wrapper with the image alone to remove the effect. Fonts and artwork are local. There are no analytics or third-party scripts.

## Local development

Use Node 24 and pnpm 10.15.1. From the repository root run `pnpm install --frozen-lockfile`, then `pnpm dev`. Open [the homepage](http://127.0.0.1:3000). Run `pnpm --filter @brewqa/web test` for summary checks or `pnpm verify` for the whole repository.

## Vercel

Import the Git repository and use **apps/web** as the project root. Enable source files outside the root so pnpm sees the workspace, shared TypeScript configuration, lockfile and plan fixtures. Use the Next.js preset, Node 24.x and the default output directory. [vercel.json](vercel.json) supplies a frozen install and the web-only build. Select `main` for production after review. The GitHub default branch may differ.

No environment variables, API tokens, database, browser binaries or Go toolchain are needed. Keep the root workspace pinned to the reviewed pnpm version. Review [Vercel plan eligibility](https://vercel.com/docs/plans/hobby) and usage in the destination team before enabling production. Hobby is for personal non-commercial use. A commercial deployment needs an eligible plan. No hosting entitlement is assumed.

Before promoting a preview, check `/`, `/docs` and `/reports` on a phone and desktop. Open the sample, then try a damaged copy. Inspect the network panel to confirm that selecting a file creates no request. Use only non-sensitive identifiers. Report bytes stay in memory until cleared or the page is closed. The checksum cannot authenticate a source.
