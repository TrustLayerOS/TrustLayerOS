# Runtime support policy

TrustLayer keeps production runtimes on maintained stable releases. The CI
matrix and package metadata are the source of truth for tested versions.
Release candidates and nightly builds are not production support targets.

| Component | Declared/runtime version | Tested in CI |
|---|---|---|
| TrustLayerOS API and worker | Go 1.27; container build uses Go 1.27.4 | Go 1.27.4 |
| Dashboard and marketing site | Node.js 22+; container uses Node 24.14.0; Next.js 16.5.1 and React 19 | Node 24.14.0 |
| TrustLayerSDK JavaScript | Node.js 22+ | Node 22, 24, and 26 |
| TrustLayerSDK Python | Python 3.11+ | Python 3.11, 3.12, 3.13, and 3.14 |
| TrustLayerOS ML service | Python 3.11 container; CI uses Python 3.12 | Python 3.12 |

The Python SDK metadata has no upper bound, as recommended by Python packaging
guidance; versions beyond the CI matrix are not claimed as tested. Reassess
the matrix when Python releases change lifecycle status.

When changing support, update package metadata, runtime images, CI, and
installation documentation together. Test the declared minimum and the
current recommended stable release before publishing. Upgrade dependencies
through lockfile-generating package-manager commands and resolve advisories
without forcing unrelated major upgrades.

Review official lifecycle schedules at least quarterly and when a supported
runtime enters maintenance or approaches end of life. Apply security updates
promptly, and publish deprecations before dropping a runtime that customers
may still use.
