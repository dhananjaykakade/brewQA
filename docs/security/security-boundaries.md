# Security boundaries

The local runner must resolve an explicit approved root and test origin. Reject traversal, links outside the root, unauthorized redirects and unexpected protocols. Default to safe reads. Require separate approval for startup, builds, writes and test identities. Use disposable data and prevent real payments. No unrestricted scans or production load tests.

The assistant can propose a plan and explain evidence. It cannot override engine policy. Pin approved assertions to a hash and do not count weakened checks as equivalent retests.

The website may publish versioned public metadata. Keep remote command execution, arbitrary URL fetching, hosted test workers, automatic report ingestion and credential handling outside its scope. The report viewer treats content as inert data and bounds resource usage.

## Private project review

The operator starts [connect](../testing/project-connection.md) with an explicit folder, relative plan and exact loopback address. A validated plan determines which permissions to display. The command supports existing HTTP and browser checks only. A separate CLI flow is required for program startup, builds, accounts, API calls and recordings.

Use a trusted, isolated computer and browser. Treat the temporary link like a key. Anyone with the link and local access may be able to make this decision. Keep private windows, terminal output, browser history and extensions in mind. A loopback service may still depend on real systems. Verify the test app and its data before granting access.

The [listener](../../engine/internal/connection/server.go) binds only to IPv4 loopback on a temporary port. It checks the exact host and random path. A GET can only show a review. A decision requires a bounded same-origin form POST with the listed choices. One decision, cancellation or a five-minute timeout closes the listener. The page uses embedded styles and no scripts, cookies or external resources. It never accepts a target, file, command, plan or fingerprint from the browser.

After approval the [command](../../engine/cmd/brewqa/connect.go) passes the same open directory and reviewed fingerprint to the shared runner. The fingerprint covers the plan, not the contents of the running app. Cancellation before approval does not start a test or write evidence. Ctrl+C during execution cannot reverse earlier effects.

A [guided retest](../testing/project-connection.md#retest-a-saved-check) accepts the run ID and check names only from the local operator. A saved summary limits membership. The original plan supplies all steps and expectations. Each retest needs new permission for the selected checks and any prerequisites. A previous grant cannot authorize another visit, screenshot or write.

The browser independently validates both summaries before comparing them. It checks their direct relationship and visible expectations, but has no access to the original dependency graph. The optional copy action includes plan and check names and a run ID. Review them before sharing. A copied request carries no permission.

## Chromium checks

The operator explicitly selects a supported browser and approves the reviewed interaction plan. Each task starts a new headless process with a disposable data directory, no existing profile, no debugging port and a private [Chromium pipe](https://developer.chrome.com/blog/remote-debugging-port). The engine closes its pipes, waits for its child and removes its temporary profile. It never requests sandbox deactivation. Restricted hosts may prevent startup.

The engine handles [paused requests](https://chromedevtools.github.io/devtools-protocol/tot/Fetch/) itself. It checks exact paths, method, resource type, size, response status and media type before giving Chromium the response. It does not forward browser headers, redirect destinations, cookies or authentication. The runner preserves the document's content security policies and adds restrictions on scripts, frames, forms and network APIs. A loopback proxy socket accepts no forwarding work. Use a disposable test environment with host-level network controls. Browser controls alone cannot contain malicious native code.

Interactions use a fixed isolated-world DOM probe and Chromium input events. Plans cannot supply executable code, custom flags, arbitrary selectors or filesystem paths for an executable. Use only non-sensitive fixture values and IDs. Check the preview privately. Browser reports record fixed codes and the failing step. JSON and MCP responses omit the input, DOM, console content and image bytes. [Visual plans](../testing/visual-checks.md) can save local PNGs with explicit capture and write permission. Check only trusted synthetic content. Hiding standard form controls cannot redact a whole page. A visual baseline must be a digest-pinned, fixed-size PNG in a prior saved run. Do not allow user-supplied image paths.

[Form visits](../testing/form-journeys.md) keep field names, labels, page values and error messages inside the browser. Local CLI output can include anonymous field numbers, flags, fixed synthetic examples and questions. Only the reviewed plan supplies typed answers. Never use real private data. A private-field hint can be incomplete. Do not share a plan preview or terminal transcript without reviewing it.

In versions 1.5 through 1.7, a `submit` step requires its own `--allow-submit` grant before any selected task starts. It checks a named submit control and native validation, then delivers a local event to page code. It never calls the browser’s native submission methods. Ordinary clicks cannot target a form’s submit button. The browser's GET scope, request interception and form restrictions still apply. Local scripts can respond to an event, so review them and use disposable pages. An API write grant cannot substitute for this approval.

For [business rules](../testing/business-rules.md), review the example, each input and the final comparison together. Changing an invalid example to a boundary case requires fresh approval even if its steps stay the same. Reports store fixed comparison labels. Task names remain visible, so keep customer details out of them.

For [rendered workflows](../testing/rendered-workflows.md), review the error marker alongside each text check. The marker is a single test ID supplied as data. No page script, CSS expression, URL or new action can be supplied through that field. A visible error stops further steps. The report keeps checkpoint numbers and progress. The page’s error message and selectors stay local to the comparison.

For [guided recording](../testing/record-replay.md), use an owner-reviewed 1.8 menu on a trusted disposable page. Recording accepts only listed numbers and explicit save approval. Supply invented values and safe labels, since the menu preview shows all values and the replay review repeats the labels. The saved recording contains fingerprints, browser, format, nonce and choice numbers. It omits field contents and page text. Keep it private. A digest is neither encryption nor proof of who recorded a visit.

Replay needs the matching project files, browser, target and a separate fingerprint. The browser compares selected control metadata and state before each action, then acts on the same checked node. A missing or changed identity blocks the action. The check cannot detect every change to event handlers, surrounding content or business logic. The two visible assertions and page audit still matter. No form submission, inventory, navigation step, screenshot or application command is available in this mode.

Each 1.2 follow step permits one explicit same-origin transition on the main frame. Unexpected paths, popup windows and redirects are blocked. Only synthetic values belong in the plan. The [local MCP server](../integrations/mcp.md) binds the root and execution grant before reading requests. A digest supplied by a model cannot enable an unconfigured server. Plan previews and route candidates may reach the host's model provider. Protect host configuration and executable paths against untrusted writes.

The Go process itself provides no operating-system sandbox. Use host restrictions appropriate to the app and stop work if the necessary isolation cannot be established.

## Application plans

[Version 1.3](../testing/app-checks.md) uses an operator-selected absolute Node path and a reviewed, hashed entry under the approved root. Validate inputs and snapshot both entries before the first effect. The engine sends exact bytes over stdin after establishing a process group or Windows job. Do not pass the runner environment, credentials, child output or shell input to the program. Entry approval authorizes code with the current user's permissions. A hash cannot constrain imports, filesystem writes, daemons or network access. Review the checkout and use a disposable environment with OS controls. Exclude hostile local processes from that environment.

Use only a throwaway test user with an explicitly approved login request. Sessions are scoped to a single run, login ID and exact loopback origin. Nothing copies cookies to a browser or an anonymous API request. Redact evidence by construction. Plan literals, task IDs, script paths and command arguments must never contain secrets.
