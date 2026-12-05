# Scope and release readiness

The original NEXUS roadmap is 90 directions, not seven portal panels. The canonical numbered registry and full Flow source have not been imported into this repository. Do not equate panel count, prototype functionality, test count, code size or a successful component CI with completion of one roadmap direction.

Owner's approximate baseline (2026-12-05): 6 of 90 directions ready (~6.7%), not independently verified against the canonical registry. No claim of 45% full-project release readiness is supported.

## Verified baseline, separate from full-project progress

- Portable portal: 7 panels in commit `77288d0576880668fc8909ecc8d51a3e1bdb9e62`.
- [Completed CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47459378870), Windows and Linux browser regression and Windows executable job succeeded. Full Flow jobs were skipped. This is a prototype, not proof of seven canonical directions.
- [Windows EXE artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47459378870/artifacts/15905103859) from that baseline.
- [Local AI isolated QA](https://github.com/Caprifan2078/NEXUS/actions/runs/47465149551) succeeded; graphical AI integration and real Ollama model quality are not thereby verified.
- [Consolidated CI at 59e8ede](https://github.com/Caprifan2078/NEXUS/actions/runs/47466179147): all 10 active jobs passed on Windows/Linux, including DOCX, direct save (mock file picker), routing, and browser-to-mock-Ollama. Full Flow jobs skipped. [Desktop EXE](https://github.com/Caprifan2078/NEXUS/actions/runs/47466179147/artifacts/15909367107), [local AI Windows experiment](https://github.com/Caprifan2078/NEXUS/actions/runs/47466179147/artifacts/15909421984). Real model quality and manual launch not verified. PDF remains a separate experiment. The canonical 90-direction mapping remains unavailable.

## Criteria to mark a canonical direction release-ready

1. Map to the exact original registry ID and acceptance criteria; no invented IDs.
2. Implement the required scope in the integrated product, not just a sidecar or sample.
3. Pass relevant unit, integration, failure-path and regression tests on supported platforms, against the same source revision.
4. Verify install/start, real representative input, persistence/recovery and relevant privacy/security behavior.
5. Produce a reproducible downloadable build and perform a representative user-level check.
6. Record the evidence (commit, test run, artifact, limitations). Missing evidence means not verified.

Only count distinct canonical IDs meeting all applicable criteria. Do not count experiments, duplicate implementations, launchers, CI infrastructure or subfeatures as additional completed directions unless the original registry explicitly defines them as such. Until the registry is recovered the exact total is unknown; report the owner's estimate separately from the verified prototype status.

PDF isolated experiment at `04675bae68b6d8ce4aaf371aecf124a46ef9ee64`: [PDF CI passed](https://github.com/Caprifan2078/NEXUS/actions/runs/47467563743), including text extraction, page references, malformed/encrypted/blank/over-limit fixtures. Integration into single-file AI executable is a new candidate and must pass its own tests. No change to the original 90-direction completion estimate.

Unified single-executable candidate `e1ee85bcd06ae730f5a9d7d6459cacfe21896b87`: [10 active CI jobs passed](https://github.com/Caprifan2078/NEXUS/actions/runs/47467955086), including Windows/Linux embedded PDF extraction and mock Ollama. [Windows unified artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47467955086/artifacts/15910406779). No OCR, actual model quality or manual launch evidence. Full Flow jobs skipped. Notebook retrieval is a subsequent candidate and does not increase the canonical completion estimate by itself.

Revision `38e2180665cf3a8ea8007cfdc258dd01913dd900`: [10 active CI jobs passed](https://github.com/Caprifan2078/NEXUS/actions/runs/47469917505); Windows [unified artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47469917505/artifacts/15910978499). Includes checked document-context workflow, Russian lexical retrieval, semantic backend and mock Ollama; no real embedding model quality evidence. Full Flow jobs skipped. The new semantic UI and complete selected-note scan are subsequent candidates, not additional verified roadmap directions.

Verified 11-panel integrated baseline at `7a3b0bdade43e5a7885025a78bca6f7aba7a6f87`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47474494324), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47474494324/artifacts/15913660492). Includes full selected-note semantic search (mock Ollama), text and JSON workbenches, worker-isolated regex, and folder inventory. Snapshot comparison and categorized navigation are subsequent candidates. No change to canonical roadmap count; Flow import and representative real-model/user-device checks remain missing.

Verified categorized 12-tool baseline at `60ef5f8251f632e16e5ad9f875bc3df101f81f82`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47477524764), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47477524764/artifacts/15915510120). Browser coverage includes 320/390/768/1280 px. No claim of visual manual review or canonical roadmap completion.

Verified 14-tool baseline `74e2b570cc29312829efa6a44f67bc616670b439`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47479178871), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47479178871/artifacts/15914598631). Distribution analysis is a subsequent enhancement, not an additional standalone panel. Canonical 90-direction mapping still unavailable.

Verified 15-tool baseline `9c303ed8e9b51d2d2fd1946110934cd3dccdbd68`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47481158452), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47481158452/artifacts/15916920512). Rational expression mode is a subsequent enhancement, not another completed direction.

Verified 16-tool baseline `593feead489886e0a2b61efb7b64ce3b8ad1936d`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47483623867), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47483623867/artifacts/15917183445). Keyed table joins are a subsequent enhancement, not another completed direction.

Verified 16-tool baseline including table joins `97e11b38037deb46fc1319d5b1793641ad631039`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47484311318), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47484311318/artifacts/15917234599). Date calculator is a subsequent candidate.

Verified 17-tool baseline `8a3792f3a29816d5d4661d116c7fddc17d8a4206`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47509637679), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47509637679/artifacts/15928795455). Workday overrides are a subsequent enhancement.

Verified 18-tool baseline `5c7c10bb9b4b0f7ca131afbf734a859d60e845e7`: [CI](https://github.com/Caprifan2078/NEXUS/actions/runs/47510813961), [Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47510813961/artifacts/15928288301). Color workbench is a subsequent candidate.
