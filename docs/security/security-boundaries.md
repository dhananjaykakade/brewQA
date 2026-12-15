# Security boundaries

The local runner must resolve an explicit approved root and test origin. Reject traversal, links outside the root, unauthorized redirects and unexpected protocols. Default to safe reads. Require separate approval for startup, builds, writes and test identities. Use disposable data and prevent real payments. No unrestricted scans or production load tests.

The assistant can propose a plan and explain evidence. It cannot override engine policy. Pin approved assertions to a hash and do not count weakened checks as equivalent retests.

The website may publish versioned public metadata. Keep remote command execution, arbitrary URL fetching, hosted test workers, automatic report ingestion and credential handling outside its scope. The report viewer treats content as inert data and bounds resource usage.

## Chromium checks

The operator explicitly selects a supported browser and approves the reviewed interaction plan. Each task starts a new headless process with a disposable data directory, no existing profile, no debugging port and a private [Chromium pipe](https://developer.chrome.com/blog/remote-debugging-port). The engine closes its pipes, waits for its child and removes its temporary profile. It never requests sandbox deactivation. Restricted hosts may prevent startup.

The engine handles [paused requests](https://chromedevtools.github.io/devtools-protocol/tot/Fetch/) itself. It checks exact paths, method, resource type, size, response status and media type before giving Chromium the response. It does not forward browser headers, redirect destinations, cookies or authentication. The runner preserves the document's content security policies and adds restrictions on scripts, frames, forms and network APIs. A loopback proxy socket accepts no forwarding work. Use a disposable test environment with host-level network controls. Browser controls alone cannot contain malicious native code.

Interactions use a fixed isolated-world DOM probe and Chromium input events. Plans cannot supply executable code, custom flags, arbitrary selectors or filesystem paths for an executable. Use only non-sensitive fixture values and IDs. Check the preview privately. Browser reports record fixed codes and the failing step without the input, DOM, console content or screenshots.

Each 1.2 follow step permits one explicit same-origin transition on the main frame. Unexpected paths, popup windows and redirects are blocked. Only synthetic values belong in the plan. The [local MCP server](../integrations/mcp.md) binds the root and execution grant before reading requests. A digest supplied by a model cannot enable an unconfigured server. Plan previews and route candidates may reach the host's model provider. Protect host configuration and executable paths against untrusted writes.

The Go process itself provides no operating-system sandbox. Use host restrictions appropriate to the app and stop work if the necessary isolation cannot be established.
