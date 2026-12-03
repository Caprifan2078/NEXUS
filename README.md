# NEXUS

Offline-first modular infrastructure (90 planned directions). The current local Flow baseline is 0.20, an alpha. This repository is being initialized: the full source snapshot is not yet committed.

## Source import
The prepared, reviewed `nexus-source-0.20.zip` is the latest source-only archive (not the distribution ZIP). Upload it to the repository root using GitHub's Add file → Upload files. The import workflow will validate the exact SHA-256, unpack only approved paths, run tests and build binaries, then publish an import branch for review. If Actions cannot write branches, the logs will report the failure; the source can still be imported manually.

Upload exactly one approved archive; earlier approved snapshots remain accepted for compatibility. The 0.20 archive contains 80 files, SHA-256 `3e8208db9329dca5656f9bdacfddebb3748abbc287435b3dc280334405d07558`. Full application CI requires the source archive.

## Shared search ranking
`components/searchrank` contains the exact reusable Go ranking and posting-list intersection package included in Flow 0.20. Its independent unit tests and race detector run even before full source import. The source copy in the portable distribution is checked for equality in full application CI. No external runtime dependencies.

Do not upload user documents, workspace backups (including combined module ZIPs), Control 90 journal snapshots, file inventory reports, plaintext document indexes (.nxi), model weights, secrets or private logs. This repository is public.

## Development
Use separate branches and pull requests. Preserve existing behavior and record actual test results. Windows and Linux are CI targets; APK and integration with the original NEXUS 0.37 core are not complete. CI is not a continuous AI agent and does not guarantee independent security auditing.
