# NEXUS

Offline-first modular infrastructure (90 planned directions). The current local Flow baseline is 0.18, an alpha. This repository is being initialized: the full source snapshot is not yet committed.

## Source import
The prepared, reviewed `nexus-source-0.18.zip` is the latest source-only archive (not the distribution ZIP). Upload it to the repository root using GitHub's Add file → Upload files. The import workflow will validate the exact SHA-256, unpack only approved paths, run tests and build binaries, then publish an import branch for review. If Actions cannot write branches, the logs will report the failure; the source can still be imported manually.

Upload exactly one approved archive; the older 0.12, 0.14, 0.15, 0.16 and 0.17 snapshots remain accepted for compatibility. The 0.18 archive contains 71 files, SHA-256 `48650531e37a27bfc3b261465a4b0c896d322b0eae6d2130de60ccd0937337d9`. No application CI has run until sources are supplied.

Do not upload user documents, workspace backups (including combined module ZIPs), Control 90 journal snapshots, file inventory reports, model weights, secrets or private logs. This repository is public.

## Development
Use separate branches and pull requests. Preserve existing behavior and record actual test results. Windows and Linux are CI targets; APK and integration with the original NEXUS 0.37 core are not complete. CI is not a continuous AI agent and does not guarantee independent security auditing.
