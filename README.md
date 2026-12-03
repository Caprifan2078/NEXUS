# NEXUS

Offline-first modular infrastructure (90 planned directions). The current local Flow baseline is 0.15, an alpha. This repository is being initialized: the full source snapshot is not yet committed.

## Source import
The prepared, reviewed `nexus-source-0.15.zip` is the latest source-only archive (not the distribution ZIP). Upload it to the repository root using GitHub's Add file → Upload files. The import workflow will validate the exact SHA-256, unpack only approved paths, run tests and build binaries, then publish an import branch for review. If Actions cannot write branches, the logs will report the failure; the source can still be imported manually.

Upload exactly one approved archive; the older 0.12 and 0.14 snapshots remain accepted for compatibility. The 0.15 archive contains 64 files, SHA-256 `e304a84932ecbc55ec43edfe9333becee6829c944254ca1bda98755168601534`. No application CI has run until sources are supplied.

Do not upload user documents, workspace backups, model weights, secrets or private logs. This repository is public.

## Development
Use separate branches and pull requests. Preserve existing behavior and record actual test results. Windows and Linux are CI targets; APK and integration with the original NEXUS 0.37 core are not complete. CI is not a continuous AI agent and does not guarantee independent security auditing.
