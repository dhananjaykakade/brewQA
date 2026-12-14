# Versioning

The private workspace manifests use 0.0.0 during setup. The blueprint’s example release numbers are illustrative.

Use semantic versions for the executable and launcher. Keep platform packages at the launcher’s exact version. Document breaking behavior and provide migration steps. During prerelease work, announce any incompatible change explicitly.

Version data formats independently. The draft HTTP example’s 1.0 marker identifies a proposed wire format. It establishes no stability guarantee until the contract is approved. Add fixtures for both accepted and unsupported versions before changing readers, preserve old evidence and document the upgrade path.
