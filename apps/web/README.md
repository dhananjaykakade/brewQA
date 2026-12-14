# Web workspace

Run `pnpm dev` at the repository root. The Next.js App Router renders the draft fixture directly from the contracts workspace. There is no client-side execution or API route. Production output is created by `pnpm --filter @brewqa/web build`.

Keep secrets, browser drivers, runner processes and customer evidence out of this package. The [system overview](../../docs/architecture/system-overview.md) explains the planned documentation and local report viewer.
