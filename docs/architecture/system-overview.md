# System overview

BrewQA divides the work into three roles. An existing assistant proposes checks. The Go process enforces approved scope and will run the checks in the same authorized environment as the app. The optional Next.js site supplies public information and reads selected run summaries inside the browser.

The [testing dashboard](../../apps/web/README.md#testing-dashboard) builds a plain-text checklist from fixed public examples. A link selects only a known example and case. The checklist carries no executable plan or permission. A person reviews the actual target, steps and grants with the local runner.

The optional [project connection](../testing/project-connection.md) belongs to the Go command. Its short-lived private page accepts only one decision about a pinned plan. The listener closes before the existing runner rechecks the instructions. The public website supplies instructions only.

For a [linked retest](../testing/project-connection.md#retest-a-saved-check), the runner derives the selection and prerequisites from the local plan and earlier run, both before and after approval. The viewer can compare two user-selected summaries locally. It never supplies the runner with steps or approvals.

The workspace owns process control, network policy, test identities, file access and local evidence. The website receives none of these by default. Local CLI operation must survive loss of internet access once prerequisites are installed.

The [website](../../apps/web/README.md) demonstrates a simulated greeting, documents the HTTP and Chromium plans and opens version 1 summaries locally. Its viewer checks size, schema, verdict and checksum. It cannot approve or execute a plan. The [local CLI](../../engine/README.md) inspects packages and workspaces, previews plans offline and runs approved HTTP checks against an explicit loopback origin. It can [verify a build, start a local app and test login and JSON endpoints](../testing/app-checks.md). It can run [Chromium interactions](../../engine/README.md#test-a-chromium-interaction), save local reports and retest selected assertions. A [local MCP server](../integrations/mcp.md) gives assistants access to the same discovery, approval and execution path with a fixed root and operator-pinned grants. Assistants can draft proposals for discovered pages. Browser tasks can [audit the final page and compare local screenshots](../testing/visual-checks.md). There is no hosted API, database, browser service or public release.

Continue with [component responsibilities](component-architecture.md), [run order](execution-lifecycle.md) and [data contracts](data-contracts.md).
