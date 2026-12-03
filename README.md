# NEXUS

Offline-first modular infrastructure (90 planned directions). The current local Flow baseline is 0.23, an alpha. This repository is being initialized: the full source snapshot is not yet committed.

## Source import
The prepared, reviewed `nexus-source-0.23.zip` is the latest source-only archive (not the distribution ZIP). Upload it to the repository root using GitHub's Add file → Upload files. The import workflow will validate the exact SHA-256, unpack only approved paths, run tests and build binaries, then publish an import branch for review. If Actions cannot write branches, the logs will report the failure; the source can still be imported manually.

Upload exactly one approved archive; earlier approved snapshots remain accepted for compatibility. The 0.23 archive contains 92 files, SHA-256 `6a30c8863f995d864ad315b1e1edd22d9b1f35f9867ea6760f0e2170881950e0`. Full application CI requires the source archive.

## Shared search ranking
`components/searchrank` contains the exact reusable Go ranking, posting-list intersection and word-trigram overlap package included in Flow 0.21. Its independent unit tests and race detector run even before full source import. The source copy in the portable distribution is checked for equality in full application CI. No external runtime dependencies.

Do not upload user documents, workspace backups (including combined module ZIPs), Control 90 journal snapshots, file inventory and directory integrity reports, plaintext document indexes (.nxi), model weights, secrets or private logs. This repository is public.

## Development
Use separate branches and pull requests. Preserve existing behavior and record actual test results. Windows and Linux are CI targets; APK and integration with the original NEXUS 0.37 core are not complete. CI is not a continuous AI agent and does not guarantee independent security auditing.
