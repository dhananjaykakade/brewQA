# Secrets and privacy

Use named references to test credentials. Never read an entire environment file to discover credentials. Give each identity its own isolated context. Prohibit production records, real payment methods and personal data in fixtures.

Before emitting an event, persisting an artifact or formatting an error, redact headers, cookies, sensitive query values and user-entered fields. Omit response bodies by default. Keep sensitive screenshots and traces opt-in. Store evidence beneath an ignored local run directory, with relative paths and a retention policy.

To share an issue, export only the required sanitized evidence and inspect it manually. Treat the local regex scan as an early warning. It cannot inspect the contents of every binary or detect every secret. Review the original DOCX and any other binary before publishing. If a secret leaks, revoke it and notify the maintainer privately.
