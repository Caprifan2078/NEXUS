# NEXUS AI Workspace — development checkpoint

2026-12-07 | PR #68 | branch qa/gpu-diagnostics-truth-and-pointer-safety-20261206

## Evidence at this checkpoint
- 4b93f30 ZIP engine installer: 10/10 active CI checks, run 47744664231.
- 3c6afb2 pinned engine download: 10/10 active checks, run 47753555860.
- aee5565 catalog and cache: 10/10 active checks, run 47753971235.
- 9b6b1ec mobile navigation: 10/10 active checks, run 47754532528.
- Real Windows CPU GGUF smoke: run 47754527150, PASS; actual engine b12894 and Stories260K weights, not a general model quality benchmark.
- 4862d8e engine benchmark: 10/10 active checks, run 47754990736; tiny real smoke 47754986203 PASS.
- Real Qwen catalog test 47754986427 failed before inference: connection error. This commit expands the exact CDN allowlist per official Hugging Face documentation, improves redacted diagnostics and adds redirect regression tests. Retest pending; do not claim Qwen inference or accuracy until verified.

## Limitations
- Full Flow source archive unavailable: two import-dependent CI jobs skipped. Workspace is a separate working component, not a complete Flow release.
- Real GPU and physical Windows desktop interactions unverified. Model downloads require explicit consent, internet, disk and RAM; no bundled weights. No training was performed.
- Preserve SHA-256 pins, path restrictions, and existing verified copies. Do not merge main or publish a release without authorization.

## Next priorities
1. Verify real Qwen download, cache reuse, inference and RU/EN sample scores.
2. Add progress/cancel and resumable model downloads; opt-in persistent chat history.
3. Evaluate larger models and real BGE-M3 retrieval against independent datasets.
