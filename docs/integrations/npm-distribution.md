# npm distribution plan

The user-facing launcher name and scoped packages remain proposals. Verify registry ownership before publishing. Build six binaries for Linux, macOS and Windows on x64 and arm64. Map Node’s win32 to Go’s windows and x64 to amd64. Windows artifacts use the .exe suffix.

The launcher will resolve one exact-version optional dependency by platform and architecture. Pass an argument array, inherit stdio and forward exit status and termination signals. Report missing or unsupported binaries clearly. Do not add postinstall execution or fallback downloads.

Validate clean installation, omitted optional dependencies, offline startup and Windows exit codes. Publish reviewed platform artifacts before the launcher and provide checksummed standalone downloads. No publishing jobs exist today.
