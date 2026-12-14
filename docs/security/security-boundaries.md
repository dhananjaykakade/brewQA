# Security boundaries

The local runner must resolve an explicit approved root and test origin. Reject traversal, links outside the root, unauthorized redirects and unexpected protocols. Default to safe reads. Require separate approval for startup, builds, writes and test identities. Use disposable data and prevent real payments. No unrestricted scans or production load tests.

The assistant can propose a plan and explain evidence. It cannot override engine policy. Pin approved assertions to a hash and do not count weakened checks as equivalent retests.

The website may publish versioned public metadata. Keep remote command execution, arbitrary URL fetching, hosted test workers, automatic report ingestion and credential handling outside its scope. A future report viewer should parse locally, treat content as inert data and bound resource usage.

The Go process itself provides no operating-system sandbox. Use host restrictions appropriate to the app and stop work if the necessary isolation cannot be established.
