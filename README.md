# NEXUS

Offline-first modular infrastructure (90 planned directions). The current local Flow baseline is 0.33, an alpha. This repository is being initialized: the full source snapshot is not yet committed.

## Source import
The prepared, reviewed `nexus-source-0.33.zip` is the latest source-only archive (not the distribution ZIP). Upload it to the repository root using GitHub's Add file → Upload files. The import workflow will validate the exact SHA-256, unpack only approved paths, run tests and build binaries, then publish an import branch for review. If Actions cannot write branches, the logs will report the failure; the source can still be imported manually.

Upload exactly one approved archive; earlier approved snapshots remain accepted for compatibility. The 0.33 archive contains 134 files, SHA-256 `f275d3ad823fc38c9cd3b30b80733373a1ec22ba34d0f6cf72486278953d30bc`. Full application CI requires the source archive.

## Shared search ranking
`components/searchrank` contains the exact reusable Go ranking, posting-list intersection and word-trigram overlap package included in Flow 0.21. Its independent unit tests and race detector run even before full source import. The source copy in the portable distribution is checked for equality in full application CI. No external runtime dependencies.

Do not upload user documents, workspace backups (including combined module ZIPs), Control 90 journal snapshots, file inventory and directory integrity reports, note revision stores and exports, plaintext document indexes (.nxi), model weights, secrets or private logs. This repository is public.

## Development
Use separate branches and pull requests. Preserve existing behavior and record actual test results. Windows and Linux are CI targets; APK and integration with the original NEXUS 0.37 core are not complete. CI is not a continuous AI agent and does not guarantee independent security auditing.

## Table converter core
`components/convert/convert_core.js` matches the engine bundled in Flow 0.32. Run `node components/convert/convert_test.js` with Node 22. Supports flat JSON object arrays and CSV/TSV, preserving numeric lexemes as strings. No network or runtime dependencies. Formula-like cells blocked by default for delimited export; no guarantee of spreadsheet safety after opt-in. The full UI remains in the source snapshot.

## Offline renamed-copy archives
`components/rename` contains the exact standalone planning and STORE-only ZIP implementation used in Flow 0.33, with tests. It never writes original files and does not implement in-place rename. CI independently verifies the generated ZIP with Python.

## Single-file local portal
Run `python portal/bundle.py` to generate `dist/NEXUS.html`, then double-click the HTML file. The portal has fourteen offline tools and a task-oriented home screen; it is not the complete Flow application. CI tests both the source portal and the isolated single-file build with network requests blocked. No external JS or installation is required.

Text comparison uses exact line-level LCS, normalizes CRLF/CR, preserves whitespace, limits input to 256 KiB and 2,000 lines per side, and exports complete JSON results. The screen previews up to 400 rows.

Local document search scans explicitly selected UTF-8 text files (100 files, 1 MiB per file, 8 MiB total). Literal phrase matching, optional case sensitivity, line/UTF-16 column locations, cancellation and JSON export of at most 500 matching lines; totals and skipped files are explicit. No persistence; this search panel does not parse PDF.

Notebook: explicit plaintext JSON backup and conflict-safe import; no browser storage because file URL persistence is browser-dependent. Maximum 200 notes, 2 MiB serialized. The editor warns on unsaved changes; downloads must be verified by the user. No encryption or automatic recovery.

## PDF tools
The offline portal creates image-only A4 PDFs from up to 30 PNG/JPEG files, with ordering, orientation and quality settings. It does not perform OCR.
The native AI workspace optionally discovers an already installed, trusted Poppler `pdftotext` executable on PATH at startup. Install Poppler separately and restart; no model or Ollama is needed for extraction. The authenticated loopback route accepts a PDF only after explicit user action (8 MiB input, first 100 pages, 512 KiB UTF-8 output, 30-second process deadline). No shell, original document filenames or model calls are used. On Windows a randomly named temporary directory contains the PDF during extraction and is removed on normal completion or error; abrupt termination or cleanup failure can leave a copy in the user temp directory. Unix uses pipes. The standalone HTML and Python fallback do not support this extractor. Poppler is not bundled or sandboxed; keep it updated and avoid untrusted PDFs. Scans without a text layer require OCR; encrypted/invalid files may fail. Linux CI uses the real installed engine; Windows availability depends on the installed executable.

## Multi-part document analysis (Preview)
In the AI chat document panel, users can explicitly analyze up to 24 original 4096-byte text parts sequentially with a fixed model and task. Each response is isolated from chat history and rendered as text. Completed parts survive a failed or cancelled request; resume requires the same document, model name and task. Export includes completion and per-part truncation flags. It is not a consolidated summary, model digest is not attested, and the report remains memory-only until exported. A new document clears the current report.

## Portable chat backups
The AI workspace exports completed user/assistant pairs, an unsent draft and the recent-context setting as plaintext JSON (v2). Restore accepts v1 and v2, validates all messages and requires confirmation before replacing an existing conversation; model selection is not changed and no inference is triggered. History is capped at 200 messages and 2 MiB of text, reserving room for a maximum-sized next answer. The source document attachment is not saved. Keep backups private; there is no automatic persistent chat database yet.

## Local knowledge base
Import up to 30 UTF-8 text or DOCX files (1 MiB per source, 4 MiB extracted text total). Atomic additions and restore, exact name/content duplicate detection, explicit plaintext JSON backup and removal. Search ranks bounded 1200 UTF-16-unit fragments by query word coverage then BM25. This is lexical retrieval. The native EXE additionally offers an opt-in experimental BGE-M3 semantic index for up to 128 complete fragments: manual `ollama pull bge-m3`, fixed 1024-dimensional vectors, bounded batches, model digest checks, cosine ranking, reciprocal rank fusion (RRF, k=60) for combined lexical/semantic search, and invalidation on document mutation. No automatic upload or model download. Semantic quality on real corpora is not yet measured. The AI edition can append a selected source with its location to the editable chat draft; no automatic inference or uploads. The base is memory-only until exported, and unsupported or invalid files cancel the entire import. PDF/OCR output can be imported as TXT.

## Local image OCR
The native workspace optionally detects a trusted Tesseract executable in PATH and its installed Russian/English traineddata. PNG/JPEG recognition uses an authenticated loopback request only on explicit user action, up to 8 MiB and 16 million pixels. Fixed language choices, a 60-second subprocess deadline, 512 KiB text limit, no shell and no model calls. The recognized text can be corrected and exported. Tesseract and traineddata must be installed separately; neither is downloaded or bundled. No OCR for multipage PDFs yet. Standalone HTML and Python fallback do not support OCR.

## Cross-platform distribution
The standalone portal is tested on Windows and Linux with Chromium, including a separate directory containing spaces and Cyrillic, and each panel receives desktop/mobile screenshots. The native Windows Flow package job remains conditional on imported full source; the launcher fixture tests do not substitute for application testing.

## NEXUS Desktop launcher (Windows x64)
`NEXUS-Desktop-x64.exe` embeds the offline portal and opens it in the default browser using Windows ShellExecuteW. No local server, installer, external runtime or administrator rights are needed. The versioned HTML cache resides under the user cache directory (`NEXUS/desktop`); it contains application code, not user notes. NTFS or another filesystem supporting hard links is required for safe publication; damaged cache files are rejected instead of overwritten. The executable is unsigned and not the full Flow application. CI verifies the executable extraction and embedded browser behavior; interactive shell launch is not exercised by headless CI. Notes still require JSON backup.

The home screen supports task search by Russian/English keywords. Backup downloads remain unconfirmed until the user explicitly confirms saving the file; a new edit invalidates the previous confirmation. Tests read JSON explicitly as UTF-8 on Windows and Linux, and source/standalone screenshots use distinct filenames.

Document search uses an incremental line scan rather than splitting the entire file into an array, with time-based cooperative yielding. A result can be copied into an editable notebook draft with source filename, selection index and location; the user explicitly saves it. The stress regression scans 4,194,304 matching lines across 8 MiB while retaining only 500 results.

DOCX search reads only standard `word/document.xml` in a bounded ZIP, using the browser's raw deflate support and CRC32 verification. It extracts plain text in XML order, including paragraphs in tables, and rejects DTDs, malformed archives and oversized XML. It does not resolve alternate package relationships or include headers, footnotes, embedded objects, page positions or formatting. Input remains limited to 1 MiB per file, 8 MiB total; extracted text has the same bounds, and main XML is limited to 2 MiB. Browser tests cover STORE/DEFLATE, split runs, tables, invalid archives and oversized XML.

Additional adversarial DOCX regressions cover incorrect CRC32 and invalid nested Word text markup. Plain UTF-8 search accounts for original byte length without re-encoding every document. All DOCX extraction is in memory; no archive members are written to disk.

DOCX validation also checks streaming ZIP data descriptors against the central directory and rejects contradictory local-header values. Regression fixtures cover a valid non-seekable ZIP writer and corrupt descriptor/header CRC fields. This is validation of the selected member, not validation of all archive metadata.

## Local audit workflow
Select files once and explicitly enable exact duplicate scanning, SHA-256 manifest generation and optional literal text search. The workflow reuses the established read-only engines and emits a versioned combined JSON report with independent stage statuses, selection indices and existing result limits. Failed stages do not erase successful results; cancellation discards the entire in-progress report. The SHA-256 stage requires unique filenames; text search applies its stricter limits to the whole selection. Each selected file is captured lazily at most once per run; all stages use copies of the same captured bytes, and read failures are cached. The combined report includes capture statistics. The cache holds up to 64 MiB of source bytes in memory, plus temporary working buffers; files are not captured simultaneously. The report is not an atomic filesystem snapshot or a digital signature. No AI, arbitrary commands, network or automatic deletion are involved. Full Flow remains separate and source import is pending.

### Validated audit plans (v1)
The audit panel can export a small JSON plan or validate and apply pasted JSON from an external planner. Example: `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"duplicates"},{"tool":"search","query":"договор","caseSensitive":false}]}`. Only duplicates, integrity and literal search are allowed. The plan has a 4 KiB input limit, unique steps, strict field/type checks, and a canonical execution order (duplicates, integrity, search). It contains no file paths; only the separately selected local files can be processed. Applying a plan does not run it: the user must explicitly press Run. Reports include the executed normalized plan. Search queries may contain sensitive text, so keep exported plans local when needed. This is a data contract for a future model adapter, not an integrated LLM. No network, shell or arbitrary command execution.

### Optional local Ollama planner
The offline portal has no network access. The separate standard-library Python CLI `scripts/ollama_plan.py` translates a UTF-8 task from stdin into a validated JSON plan. Install Ollama yourself, disable its cloud features (OLLAMA_NO_CLOUD=1 on the Ollama server), and choose an exact already-installed local model from `ollama list`. The adapter only connects to 127.0.0.1, checks the installed model list, rejects cloud-marked models, does not follow redirects or use proxy environment settings, and never downloads models. For stronger privacy also block external network access for the Ollama process; loopback alone cannot guarantee that a separate server never forwards data.

Example in Windows cmd, with task.txt saved as UTF-8 and MODEL replaced by an installed model name:
```cmd
python scripts\ollama_plan.py --model MODEL < task.txt > plan.json
```
Exit code 0 means validated JSON on stdout; exit code 2 means no usable plan. Paste the output into the audit panel, check the selected tools and search phrase, apply, select local files, then explicitly run. Only task text and the schema go to Ollama; no file contents or names are collected by the adapter. Model plans can be semantically wrong even if valid. This is not a general agent and never executes plans. Tests use a loopback mock server, not real inference. Python 3.10+; no pip dependencies. The timeout is a socket timeout, not a strict whole-request deadline.

### Model selection benchmark (synthetic corpus v1)
`scripts/planner_benchmark_cases.json` contains 48 synthetic tasks (24 RU, 24 EN; 12 supported and 12 unsupported per language). It covers single/multiple tools, literal text, case sensitivity, negation, ambiguity, unsupported/mixed/destructive actions and instruction injection. Expected plans are manually specified for the current three-tool contract. The corpus is a development benchmark, not an independent or comprehensive measurement of AI capability.

Run against explicitly installed local models (replace MODEL_A and MODEL_B with exact names):
```cmd
python scripts\planner_benchmark.py --model MODEL_A --model MODEL_B > planner-benchmark.json
```
One to four models, 18 requests per model, sequential execution; no automatic model download or plan execution. Progress goes to stderr, final JSON to stdout. Report includes corpus and planner source SHA-256, model digest before/after when available, per-language/category metrics, and elapsed request times including installed-model checks. A digest mismatch invalidates a fair comparison. Timing includes loading and transport, not just inference; repeat runs and use comparable hardware/settings. Correctness requires exact tool set, literal query and case-sensitivity flag. Only explicit structurally valid empty plans count as refusals. Transport/malformed-response failures are errors, never correct refusals. The false-accept rate counts valid executable plans on unsupported cases. Tests validate evaluation arithmetic with synthetic oracle and deliberately incorrect outputs; those tests do not measure real model accuracy. Use cloud-disabled local Ollama; socket timeout is not a hard total runtime deadline.

### Optional integrated local planner workspace
With Python 3.10+ and an already-installed, cloud-disabled local Ollama model, run from the repository root (replace MODEL with its exact installed name):

```cmd
python scripts\local_planner_workspace.py
```

This optional mode opens a browser workspace on a random loopback port. In "Комплексная проверка файлов", enter the task and choose "Сформировать план". The returned plan is placed in the existing editable JSON draft; review it, explicitly apply it and separately run the audit on selected files. No manual copying is needed. The standard standalone HTML and Windows EXE still have network-disabled CSP and do not include this server. There are no additional Python runtime dependencies. Stop the optional server with Ctrl+C; do not share its session URL.

The server exposes only the session page and its JSON planning endpoint, checks exact Host and Origin plus a random session token, rejects oversized and malformed requests, disables caching and framing, and permits one inference request at a time. Only task text is sent to Ollama; selected files and audit results remain inside the browser. The planner still needs user review, and localhost is not isolation from other software on the same machine. Disable Ollama cloud features and restrict its network access if confidentiality is required. Cancelling the browser wait does not guarantee cancellation of model inference. Browser and HTTP regression tests use mock inference; actual model accuracy and native interactive launch are not established by these tests.

The optional workspace now starts even when Ollama is unavailable. The audit panel discovers installed local model names, filters remote-marked/cloud names and duplicate entries, and lets the user explicitly select a model. Refresh the list after starting Ollama or changing installed models. A disappearing selection is cleared (or an explicitly configured preferred model is restored); no arbitrary fallback model is chosen. `--model MODEL` is optional and specifies a preferred model. Generation rechecks the exact model against the installed list. Discovery uses a short socket timeout and the same session authorization and busy guard as planning. This does not install models or package the Python workspace into the standard EXE.

### Windows AI launch package
Build with `python scripts/package_ai_windows.py`. The resulting `dist/NEXUS-AI-Windows.zip` contains an explicit source allowlist, reproducible ZIP metadata, SHA-256 manifest, instructions and `Start-NEXUS-AI.cmd`. Extract the entire archive and double-click the launcher. Requires installed Python 3.10+ and Ollama with an installed local model for AI; no automatic runtime installation. The standard offline EXE remains separate. CI verifies repeat builds, archive contents, manifest hashes and isolated workspace initialization under a path containing spaces and Cyrillic. Interactive double-click and real inference are not tested by the package regression. The manifest detects accidental changes but is not a signature.

### Native local planner (Go)
The dependency-free Go module in `components/localplanner` provides the native planning client and console entry point. Build with `go build ./cmd/nexus-plan` from that directory. The Windows CI artifact is `NEXUS-Plan-Windows-x64.exe`. No Python runtime is required for this CLI; an installed cloud-disabled Ollama and a local model are still needed.

```cmd
NEXUS-Plan-Windows-x64.exe -list
NEXUS-Plan-Windows-x64.exe -model MODEL < task.txt > plan.json
```

The client uses a fixed IPv4 loopback endpoint, rejects redirects and proxies, checks installed model names, limits response bytes and JSON nesting, rejects duplicate keys, and canonicalizes the same three-tool plan contract. Invalid Unicode and replacement characters are conservatively rejected. The CLI uses a total deadline for discovery plus generation and supports interrupt cancellation of HTTP waiting; this does not guarantee Ollama stops inference. Explicit empty plans are refused, not executed. The native CLI does not yet replace the Python browser workspace or its optional Windows ZIP. Plans must still be reviewed and explicitly applied in the portal. Tests use local mock HTTP servers; actual model accuracy is not established by those tests.

### Native AI workspace (single executable)
The new Go command `components/localplanner/cmd/nexus-workspace` embeds the existing audit UI at build time. From the repository root, run `python scripts/build_native_workspace.py`, then build from `components/localplanner` using `go build ./cmd/nexus-workspace`. Python is required only to generate the embedded HTML at build time. The resulting console executable starts a random IPv4 loopback server and opens the audit panel in the default browser. It supports `-no-open`, `-model`, `-ollama-port`, and `-timeout`; stop with Ctrl+C. Ollama and a local model are still external prerequisites for AI. The server does not read or upload selected files. Session capability, exact Host/Origin checks, bounded JSON, independent plan revalidation and an inference slot protect the local endpoint. Closing the browser request cancels Go's upstream HTTP wait but does not guarantee Ollama terminates inference. The standard offline EXE and Python workspace are retained. The new Windows CI artifact is `NEXUS-AI-Workspace-Windows-x64`, with browser regression against the actual executable and a mock Ollama. Native interactive desktop launch and real model accuracy still need verification. No automatic model download.

### Hardware diagnostics and local model fit
The native AI workspace reports OS, architecture, logical CPU thread count, total physical RAM and currently available RAM where supported (Windows via GlobalMemoryStatusEx; Linux via /proc/meminfo). It reads installed model metadata from Ollama's local `/api/tags` endpoint, including file size, parameter size and quantization when supplied. The UI shows a conservative file-size-to-available-RAM heuristic: headroom (at most half), tight (up to three quarters), or pressure. This is not a benchmark or a guarantee of compatibility: this RAM heuristic does not predict GPU memory, runtime overhead, context length, concurrent processes or tokens/sec. Separate GPU telemetry is shown only when the operating-system driver exposes trustworthy measurements. On unsupported operating systems, RAM fit is shown as unknown. Diagnostics stay on loopback and are not sent to the model. The Python workspace gracefully falls back to model-list-only mode.

### Local inference speed benchmark
The local AI panel includes an explicit **Измерить скорость** action. It sends a fixed, non-user prompt directly to the configured loopback Ollama instance and caps generation at 96 tokens while leaving the model’s configured context unchanged. The result reports model load time, prompt evaluation, generation time, output token count and Ollama-reported tokens/second. The panel keeps up to three recent samples per model in the current session and shows their median speed for side-by-side comparison; refreshing the model inventory clears this temporary comparison. No selected audit task, user file or file content is included in the benchmark request. The model may remain loaded for up to five minutes, as configured in the request, and the test can temporarily use CPU/GPU and RAM; run it only when convenient. Compare models under the same power mode, context and system load, and repeat after warm-up: this is a practical sample, not a standardized benchmark.

The native CLI supports the same operation without reading stdin:
\`NEXUS-Plan-Windows-x64.exe -benchmark -model qwen3:8b\`
Use the exact model name shown by \`-list\`. The Python fallback supports \`python scripts/ollama_plan.py --model qwen3:8b --benchmark\`.


## Local AI hardware telemetry

The optional local Ollama workspace now separates three kinds of evidence:

- **System RAM hint:** a conservative file-size heuristic only. It is not a prediction of peak memory use or a guarantee that a model will load.
- **NVIDIA device telemetry:** when nvidia-smi is installed and responsive, NEXUS runs a fixed read-only query with a two-second timeout and reports each NVIDIA adapter's name, driver, total/free/used VRAM and utilization. No shell is invoked. Missing telemetry is reported as unsupported/unavailable; it is never interpreted as proof that no GPU exists. On Windows, EnumDisplayDevicesW enumerates display adapters and the documented D3DKMT `D3DKMTOpenAdapterFromGdiDisplayName` + `D3DKMTQueryAdapterInfo` (`KMTQAITYPE_GETSEGMENTSIZE`) query can report the adapter's dedicated-video-memory capacity for AMD/Intel and other WDDM adapters. This is capacity only: D3DKMT does not provide current usage or utilization in this query, and shared system memory is never labeled as dedicated VRAM. If the driver rejects the query, capacity remains unknown. On Linux, DRM sysfs can expose AMD and supported Intel discrete-adapter VRAM capacity and usage through driver-exported `mem_info_vram_*` and `gpu_busy_percent` attributes; absent or contradictory values remain unknown. NVIDIA live telemetry continues to come from `nvidia-smi`; Ollama `/api/ps` separately reports per-model runtime VRAM when available.
- **Ollama runtime telemetry:** GET /api/ps is queried without loading or unloading models. NEXUS reports the size_vram allocation for models already loaded by Ollama, plus context_length when the installed runtime supplies it. Unloaded models have no measured VRAM requirement, and a missing runtime metric remains unknown rather than being guessed.

References: [Ollama API — List Running Models](https://github.com/ollama/ollama/blob/main/docs/api.md#list-running-models), [NVIDIA nvidia-smi query reference](https://docs.nvidia.com/deploy/nvidia-smi/index.html), [Windows EnumDisplayDevicesW](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumdisplaydevicesw), [D3DKMTQueryAdapterInfo](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/d3dkmthk/nf-d3dkmtqueryadapterinfo), [KMTQAITYPE_GETSEGMENTSIZE](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/d3dkmthk/ne-d3dkmthk-_kmtqueryadapterinfotype), and [D3DKMT_SEGMENTSIZEINFO](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/d3dkmthk/ns-d3dkmthk-_d3dkmt_segmentsizeinfo). Linux DRM sysfs attributes are driver-defined and read directly from `/sys/class/drm`; missing attributes are treated as unknown. The [Linux kernel AMDGPU documentation](https://docs.kernel.org/6.18/gpu/amdgpu/driver-misc.html) specifies `mem_info_vram_total` and `mem_info_vram_used` in bytes; [ROCm SMI documentation](https://rocm.docs.amd.com/projects/rocm_smi_lib/en/develop/) describes the driver's `gpu_busy_percent` counter.

The native Go workspace and Python fallback share the same response shape. Hardware probing is performed only when the user opens or refreshes diagnostics; ordinary model validation and inference do not launch nvidia-smi.

### Local planner quality benchmark

Run `python scripts/planner_quality.py --model MODEL > quality.json` with an exact installed local Ollama model name and cloud features disabled. This explicitly runs 18 synthetic Russian/English tasks, never reads user files and never applies the generated plans. It compares normalized plans exactly, including case sensitivity, and distinguishes explicit refusals from malformed/unavailable responses. The JSON report includes a versioned corpus hash, language/category breakdowns and per-case elapsed time. Each case makes a local model-list request and an inference request; use `--timeout` (1–120 seconds per request) to bound each request. Compare only reports using the same corpus hash, implementation fingerprints and settings; the score is a small public audit-planner benchmark, not general intelligence, a held-out evaluation or a speed ranking. Version 2 reports the model SHA-256 digest returned by Ollama before and after the benchmark, rejects changed identities, and explicitly marks missing digests as unknown. Matching boundary digests are not an atomic pin of the model throughout inference. The implementation fingerprints describe the source files on disk, not a signed build or runtime attestation. CI uses deterministic fixtures, not real model inference.

The optional browser workspace (native EXE and Python fallback) also exposes a quality check in the audit panel. It uses the same fixed corpus and the existing authenticated plan endpoint, sequentially, with progress and user cancellation of waiting. It does not write or execute plans, and the final percentage is shown only when all cases complete. Browser results are session-only and identify the selected model by name; use the Python CLI report for boundary digest checks and implementation fingerprints. Cancellation cannot guarantee immediate termination of an upstream Ollama inference.
