# System overview

BrewQA divides the work into three roles. An existing assistant proposes checks. The Go process enforces approved scope and will run the checks in the same authorized environment as the app. The optional Next.js site supplies public information and can later read sanitized reports inside the browser.

The workspace owns process control, network policy, test identities, file access and local evidence. The website receives none of these by default. Local CLI operation must survive loss of internet access once prerequisites are installed.

Today the web preview shows a static example. A Go test reads it and the contracts package validates its shape. The [local CLI](../../engine/README.md) inspects one project, previews plans offline and runs approved HTTP checks against an explicit loopback origin. It can run [Chromium interactions](../../engine/README.md#test-a-chromium-interaction), save local reports and retest selected assertions. There is no hosted API, database, browser service or public release.

Continue with [component responsibilities](component-architecture.md), [run order](execution-lifecycle.md) and [data contracts](data-contracts.md).
