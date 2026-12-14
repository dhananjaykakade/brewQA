# Release process

No release is authorized by repository setup. Resolve the license, private reporting route, package names and ownership before publishing.

1. Select a reviewed commit from main with all required checks green. Confirm fixture verdicts, measured benchmarks, platform coverage and supported hosts.
2. Review dependency licenses, provenance, checksums and release notes. Separate untested targets from verified targets.
3. Use protected, trusted publishing credentials only after explicit approval. Publish native packages before the matching launcher. Verify clean installation and standalone downloads.
4. Check web hosting eligibility and actual quotas independently. Use static documentation if hosting requirements cannot be met at the agreed budget.
5. For rollback, point users to the last verified version, deprecate an affected npm version when authorized, and issue a corrected release. Never silently replace published bytes or move an existing release tag.

The [versioning policy](versioning.md) addresses compatibility. Record exact evidence and unresolved limitations in the release notes.
