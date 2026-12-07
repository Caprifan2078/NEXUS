# NEXUS AI Workspace — development checkpoint

2026-12-07 | PR #68 | branch qa/gpu-diagnostics-truth-and-pointer-safety-20261206

## Evidence at this checkpoint
- 4b93f30 ZIP engine installer: 10/10 active CI checks, run 47744664231.
- 3c6afb2 pinned engine download: 10/10 active checks, run 47753555860.
- aee5565 catalog and cache: 10/10 active checks, run 47753971235.
- 9b6b1ec mobile navigation: 10/10 active checks, run 47754532528.
- Real Windows CPU GGUF smoke: run 47754527150, PASS; actual engine b12894 and Stories260K weights, not a general model quality benchmark.
- 4862d8e engine benchmark: 10/10 active checks, run 47754990736; tiny real smoke 47754986203 PASS.
- Real Qwen catalog test 47754986427 failed before inference: connection error. This commit expands the exact CDN allowlist per official Hugging Face documentation, improves redacted diagnostics and adds redirect regression tests. Retest 47755616558 PASS: actual pinned Qwen2.5 0.5B Q4_K_M, 491400032 bytes, independent SHA-256 verified, download 3.197 s, cache 0.842 s, startup 0.758 s, generation 41.681 tokens/s, 96 output tokens. RU 3/4, EN 3/4 (small exact suite, not a general quality measure). PR run 47755622807 passed all 10 active checks; parallel push run 47755616585 exposed a Windows timer-resolution flake in TestLlamaBenchmarkTimings. This follow-up accepts measured zero wall duration while still requiring positive engine generation time; retest pending.

## Limitations
- Full Flow source archive unavailable: two import-dependent CI jobs skipped. Workspace is a separate working component, not a complete Flow release.
- Real GPU and physical Windows desktop interactions unverified. Model downloads require explicit consent, internet, disk and RAM; no bundled weights. No training was performed.
- Preserve SHA-256 pins, path restrictions, and existing verified copies. Do not merge main or publish a release without authorization.

## Next priorities
1. Confirm the Windows timer-resolution regression fix in CI; extend independent quality evaluation to more models.
2. Add progress/cancel and resumable model downloads; opt-in persistent chat history.
3. Evaluate larger models and real BGE-M3 retrieval against independent datasets.

## Additional verified development cycle
- 14d0f6e: 10/10 active checks, run 47756020700; Windows timer-resolution fix verified.
- 8aee629: 10/10 active checks, run 47816112769. Native explicit chat snapshots tested across separate executable launches; damaged snapshots and confirmed deletion; plaintext, max 20, no autosave. Multiple independent processes may race the inventory limit.
- fe7cc92: 10/10 active checks, run 47816692755. Actual byte progress, native Windows Shell progress dialog, cancel/error cleanup tests. Physical dialog interaction not verified; no partial resume yet.
- This comparison commit adds three real pinned models on one CPU runner, 16 synthetic exact-answer prompts, fixed greedy temperature/seed, Qwen3 nonthinking mode for controlled prompts only. It also checks ordinary production chat separately. Results are not yet established. No training or redistribution of weights.

## 2026-12-07 comparison and recovery acceptance
- 860d55e: PR run 47817359841 passed 10/10 active jobs. Real comparison 47817349907 passed all three models. Strict format scores 7/16, 13/16, 13/16; speed 32.831, 14.148, 5.626 tok/s on one Windows CPU runner. Qwen1.5B weights 1117320736 bytes. Correcting only the legitimate 'кот' translation in case 3 yields 7/16, 14/16, 14/16 without rerunning models. This is not a general semantic score or training.
- 8648aa9: PR run 47820758561 passed 10/10 active jobs. Opt-in autosave, two-slot recovery, revision CAS, process-death lock release, stale-tab refusal, independent native-process restart and forgetting. Plaintext, explicit restore, latest unsaved changes can be lost; not secure erasure. The 7296512-byte Windows EXE was checked against artifact 16060840689 (archive SHA-256 a8656b43bab84939b9e6ba27d17651c4c13ee7f4ca1f09330f09ff46f38d9551).
- This commit adds one bounded same-download range retry, strong ETag, exact size and full final hash; cross-launch resume remains pending. CI pending.

## Transfer recovery checkpoint
- 3f84a01: run 47821502383 passed 10/10 active checks; real Qwen smoke 47821491410 passed. Same-session range retry verified by synthetic fault tests; actual remote smoke uses full download.
- This commit adds persistent per-pinned-model partials, OS writer lock, prefix hash on resume, exact range verification, and publication only after full digest. Tests include cancellation/restart, stale validator, corrupt prefix, no validator, and lock conflict. CI pending; real CDN resume is not yet verified. Applied model-download-resilience skill.

## Persistent transfer acceptance checkpoint
- 7c00d87 and e96d94e: persistent model-specific partials and corrected transfer-rate calculation (exclude already cached bytes). Added real cancellation/resume test to Qwen smoke; not executed yet.
- Local Linux isolated Go harness: exact Git blobs for model_persistent.go (785e3f4), model_resume.go (10ca83e), model_progress.go (642b149), model_persistent_test.go (560ea96), gguf_header.go (0753e30), recovery_lock_linux.go (1215a06). Supporting harness uses minimal equivalents for catalog lookup and HTTP fixtures; not full application. 10 fixture scenarios passed, plus actual child process termination/resume on Linux, 10 repeated race runs, go vet, and Windows amd64 test-module cross-compile. Crash test blob locally df6760354624247b00ed89edd5194f8f277703a3. No live CDN test or native Windows execution confirmed for this version. Power-loss durability not tested.
- GitHub push CI 47900263441 and real Qwen smoke 47900267824 returned startup_failure before any jobs started; PR CI absent. Cause unavailable; do not assume billing or rerun blindly. Local network DNS cannot resolve github.com, preventing a full checkout.
- Latest full CI + real Qwen verified application remains 3f84a01, PR run 47821502383 and real run 47821491410. Windows artifact 16058764716: ZIP SHA-256 5be7cd1194fa2c09e10a8e899399be31c19e04b5ad4ce74c5ba8ef54cd3cece4; EXE 7302656 bytes, SHA-256 c97a5f4531300897ac8ba23dc3ab745bc3d6fdee041b7fea167444b84a561122. Archive CRC and PE AMD64 confirmed. This EXE has same-session retry, not persistent resume.
- Next: restore CI availability, validate actual CDN range responses on Windows, test low disk space and native UI, then evaluate startup/search latency. Do not change main or publish release.

## Cache traversal regression checkpoint
- cb3153b PR CI 47900485450 completed with startup_failure; no application tests confirmed. Direct Git clone still fails DNS in the local environment.
- 25368d5 fixes silent truncation at the first 1024 directory entries: bounded 64-entry batches, cancellation even for an empty cache, and explicit failure at more than 4096 scanned entries if no verified hit. The limit is a conservative operational choice, not a performance benchmark. Existing model SHA-256 and GGUF validation are unchanged.
- b32007a adds production regression tests for late cache reuse without HTTP, explicit scan limit and cancellation. Local isolated Go harness (real filesystem, exact traversal function, simplified verification fixture): all three scenarios failed with original implementation; all three passed with corrected implementation in three repeated race-detector runs; go vet and Windows amd64 harness cross-compilation succeeded. Full production tests, physical Windows and real model downloads remain unverified. No new package issued. No CI runs were listed for b32007a at time of check.
- Next: confirm CI for the production regression tests; restore full checkout/CI access; verify real CDN resume and low disk space. Keep main unchanged.

## Temporary HTTP recovery checkpoint
- 6075eea PR CI 47907370358 and push CI 47907357907 both succeeded. PR: 10 successful jobs, two skipped (full Flow unavailable); Linux race detector, Windows and Linux native planner tests and Playwright passed. Windows workspace artifact 16096534955 (archive metadata SHA-256 ea239be233a131d400abc5c6addf9102f3f7971babd33601f2f33006d5f67683; 3102618 bytes; not independently downloaded in this cycle).
- a389aeb prevents temporary HTTP 408, 429, and 5xx responses from causing deletion of the saved model prefix. Response bodies are never appended on these statuses; 200, 404, 412, 416 and invalid 206 still reject the partial. No automatic additional retry or change to SHA-256/ETag validation.
- Local isolated Go harness used exact model_resume.go original blob 10ca83e8406d28e64a254dcd3b5c20886b5720df and corrected blob 7db2981a59efe9e9a0ffdeeb85b59d6274668848; simplified supporting types and HTTP transport fixture. Before fix 4/10 passed; after fix 10/10 passed in 10 race-enabled runs, go vet passed and Windows amd64 test binary cross-compiled. Direct git ls-remote failed DNS; full repository not checked out locally.
- 7bbbc5e adds production persistent-download integration tests for actual prefix and manifest retention, subsequent valid 206 and full digest, and discarded invalid partials. No CI run listed for this commit yet. Real CDN tests, physical Windows GPU and disk exhaustion still pending. No new model training or release. Continue existing PR #68, keep main unchanged.

## Disk-write rollback checkpoint
- 57ec597 PR CI 47908464961 and push CI 47908447229 both succeeded. PR jobs: 10 successful, 2 skipped (full Flow absent). Windows workspace artifact 16098094676, archive metadata SHA-256 a25715f16bb9afda2fdf607b334b9158285a5f75f2ca37e74f296500753804a6, 3102725 bytes, not independently downloaded.
- c0672f8 tracks the last successful byte boundary when a write fails. b32f018 uses rollback in both initial and resumed persistent downloads. A nonempty previously validated prefix can survive a write error only if the file is regular, size is bounded, truncate succeeds, and Sync succeeds. No ETag, oversized/invalid files and failed rollback still discard. Full SHA-256 and GGUF checks on future publication remain mandatory.
- e9711d7 adds fault-injection tests. Local Go 1.23.2 Linux harness verified Git blob 8176a9feeeddd2aedd482db52a46b02f16b5592d and exact test blob 27005600ec9f333f5f88837a0efc8211d944caa7. Old discard-policy simulation failed 4 of 7 table cases; corrected code passed all 7 plus invalid-file tests, five repeated race runs, go vet and Windows amd64 test cross-compilation. Used real temporary files and injected writer errors, not a physically full disk; full production call-site behavior awaits CI. Applied fault-injection-matrix skill. Direct git ls-remote still fails DNS. No real CDN, physical GPU or model-training result added.
- Next: confirm full CI, add end-to-end persistent writer-failure/restart test, verify actual CDN resume and disk quota on a dedicated test volume; then measure startup latency. No main merge or release publication.

## Kernel write limit and access failure checkpoint
- e6e2082 push CI 47915553535: 10 active jobs succeeded, two Flow import-dependent jobs skipped. Windows artifact 16103516182 (3104395 bytes, metadata SHA-256 301c4307347480943928392bc902bc6d899951b4c7e5ff9732f2f7b8c72046da, not independently downloaded).
- 3210684 adds a Linux-only child-process RLIMIT_FSIZE test. Actual kernel write refusal at 32775 bytes in both fresh and resumed downloads, exact 32768-byte prefix and validator survive; parent resumes via fixture HTTP 206 and validates final SHA-256. Old unconditional discard policy simulation failed both cases; current rollback passed both, five repeated race-enabled runs. No real disk exhaustion or live CDN.
- 143040b8 distinguishes missing/invalid partial metadata from permission and other I/O failures; no reset or network request when existing potentially valid partial cannot be accessed. e166e7c adds Linux permission regression tests, skipped only when running as root. Locally ran unprivileged as oai: both cases failed before the fix (files deleted); both pass after restoration of permissions and complete digest verification. Combined four scenarios passed three repeated race-enabled runs and go vet.
- Exact local Git blobs: original persistent cf9b75a7bef669d542a9c7a107d0bc6d904ca078, corrected edcaf7f4c2254b6591c9c5c9f78ee73a88939fc3, progress 8176a9feeeddd2aedd482db52a46b02f16b5592d, resume 7db2981a59efe9e9a0ffdeeb85b59d6274668848, quota test e34948f8d35a2300c5181fe706e35e800c3fa66b, access test d4b62ddc893b10f9946cdac25f19d50fdfb41f8f. Supporting harness uses simplified catalog/cache/HTTP/GGUF helpers and real OS files and locks; not full repo. Direct clone still DNS failure. Full new CI, Windows access behavior, real CDN resume and hardware testing pending. No model training, main merge or release.

## Managed engine readiness checkpoint
- 8836745 PR CI 47917205569 and push CI 47917193085 succeeded; PR 10 active jobs passed, two full Flow jobs skipped. Windows workspace artifact 16104022052, 3104816 bytes, metadata SHA-256 051e71b50cf483056a1e5faf5f2f5ced826c6ab90ee32be59d6c0be4993a019b; not independently downloaded.
- 455bf89 adds readiness helper, 4fa0e67 adds tests, 68e46c1 integrates it into managed llama startup. Probe immediately, every 50 ms during initial 250 ms, then wait 250 ms between attempts. The same model alias and unauthenticated request rejection remain mandatory; check cancellation and child exit before accepting readiness.
- Local Go 1.23.2 Linux module: exact Git blob 2ccc97fd5a341f5e31bc5cf4e671bf5b41d808ca and test blob 5ceb50848bf0edb7f664babfc4e36f882c4770de. Seven scenarios passed three race-enabled runs, go vet and Windows amd64 test cross-compile. Synthetic readiness benchmarks (5 iterations, 2 runs each): immediate old 250.436/250.439 ms, new 0.002137/0.005208 ms; ready after 50 ms old 250.536/250.770 ms, new 50.621/50.269 ms. Only polling delay measured, not model load latency; old polling control mimics 250 ms ticker. Longer slow probes now wait between attempts, not a fixed-rate ticker. No model quality, GPU or memory improvement claimed. Applied forge-performance skill.
- Direct git ls-remote fails DNS. Full production lifecycle and CI for this change pending. Continue PR #68 without merging main; next verify actual engine startup on CI and evaluate memory overhead and model inference separately.

## HTTP response ordering checkpoint
- f069a29 push CI 47919883410 succeeded (10 active jobs); PR CI 47919899991 failed only Linux portal/test_local_planner.py: quality check stopped at 15/18 with busy/session error. Native planner jobs passed both platforms. This is an observed intermittent failure, not a fully green PR.
- Python WorkspaceHandler formerly released inference_slot after reply; sequential HTTP requests could race response visibility and slot release. Local standalone real-socket Python experiment with a controlled post-response pause reproduced old HTTP 429 and corrected HTTP 200; true overlapping computation remained rejected. Three isolated tests passed. This experiment is not a full checkout or a test of the exact production handler.
- 26aa6e4 serializes responses under the slot, releases in finally, then sends HTTP response. Existing status codes and request validation preserved. ab63bd0 adds route-level regression coverage (13 responses) plus deterministic sequential request during response cleanup. 967a448 runs the Python workspace unit tests on both portal-browser matrix platforms regardless of full Flow availability.
- New CI at 967a448: PR 47926991223, push 47926979024 queued at inspection. Production regression tests not yet verified; direct git ls-remote still failed DNS. No model quality or latency benchmark added. Go workspace has a similar deferred release pattern, not changed in this cycle; inspect and test separately. Keep main and releases unchanged.
