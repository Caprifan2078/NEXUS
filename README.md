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
Run `python portal/bundle.py` to generate `dist/NEXUS.html`, then double-click the HTML file. The portal has seven tool panels and a task-oriented home screen; it is not the complete Flow application. CI tests both the source portal and the isolated single-file build with network requests blocked. No external JS or installation is required.

Text comparison uses exact line-level LCS, normalizes CRLF/CR, preserves whitespace, limits input to 256 KiB and 2,000 lines per side, and exports complete JSON results. The screen previews up to 400 rows.

Local document search scans explicitly selected UTF-8 text files (100 files, 1 MiB per file, 8 MiB total). Literal phrase matching, optional case sensitivity, line/UTF-16 column locations, cancellation and JSON export of at most 500 matching lines; totals and skipped files are explicit. No persistence or PDF parser yet.

Notebook: explicit plaintext JSON backup and conflict-safe import; no browser storage because file URL persistence is browser-dependent. Maximum 200 notes, 2 MiB serialized. The editor warns on unsaved changes; downloads must be verified by the user. No encryption or automatic recovery.

## Cross-platform distribution
The standalone portal is tested on Windows and Linux with Chromium, including a separate directory containing spaces and Cyrillic, and each panel receives desktop/mobile screenshots. The native Windows Flow package job remains conditional on imported full source; the launcher fixture tests do not substitute for application testing.

## NEXUS Desktop launcher (Windows x64)
`NEXUS-Desktop-x64.exe` embeds the seven-tool portal and opens it in the default browser using Windows ShellExecuteW. No local server, installer, external runtime or administrator rights are needed. The versioned HTML cache resides under the user cache directory (`NEXUS/desktop`); it contains application code, not user notes. NTFS or another filesystem supporting hard links is required for safe publication; damaged cache files are rejected instead of overwritten. The executable is unsigned and not the full Flow application. CI verifies the executable extraction and embedded browser behavior; interactive shell launch is not exercised by headless CI. Notes still require JSON backup.

The home screen supports task search by Russian/English keywords. Backup downloads remain unconfirmed until the user explicitly confirms saving the file; a new edit invalidates the previous confirmation. Tests read JSON explicitly as UTF-8 on Windows and Linux, and source/standalone screenshots use distinct filenames.

Document search uses an incremental line scan rather than splitting the entire file into an array, with time-based cooperative yielding. A result can be copied into an editable notebook draft with source filename, selection index and location; the user explicitly saves it. The stress regression scans 4,194,304 matching lines across 8 MiB while retaining only 500 results.

DOCX search reads only standard `word/document.xml` in a bounded ZIP, using the browser's raw deflate support and CRC32 verification. It extracts plain text in XML order, including paragraphs in tables, and rejects DTDs, malformed archives and oversized XML. It does not resolve alternate package relationships or include headers, footnotes, embedded objects, page positions or formatting. Input remains limited to 1 MiB per file, 8 MiB total; extracted text has the same bounds, and main XML is limited to 2 MiB. Browser tests cover STORE/DEFLATE, split runs, tables, invalid archives and oversized XML.

Additional adversarial DOCX regressions cover incorrect CRC32 and invalid nested Word text markup. Plain UTF-8 search accounts for original byte length without re-encoding every document. All DOCX extraction is in memory; no archive members are written to disk.

DOCX validation also checks streaming ZIP data descriptors against the central directory and rejects contradictory local-header values. Regression fixtures cover a valid non-seekable ZIP writer and corrupt descriptor/header CRC fields. This is validation of the selected member, not validation of all archive metadata.

## Local task suggestions
The home screen accepts Russian and English task descriptions and suggests only existing panels. Deterministic rules, not a neural model. Ambiguous requests list choices, unknown/negated/destructive requests require manual selection. No automatic navigation, tool execution, file access or persistence; user clicks a suggested link. Unit regression covers 40 examples and 2,197 token combinations. PDF/XLSX requests are not routed as supported input in this standard build.

Generic file-finding requests do not imply content search; explicit content terms or search-inside wording are required. Additional destructive verbs trigger manual choice.

## Experimental local AI workspace
Build with `python portal/build_local_ai.py`, then from integrations/telegram-bridge run `go run . local serve ../../dist/NEXUS-local-ai.html`. Open the printed loopback address in a browser. Use only a trusted generated HTML file; no automatic model download or file access. The server binds to an ephemeral IPv4 loopback port, enforces exact Host/Origin and a per-session random token, accepts bounded JSON and allows one concurrent model request. The browser never automatically opens a suggested panel or executes a tool. Ordinary standalone HTML keeps its network-denying CSP. Ollama must already be running with installed models; disable Ollama cloud/network access independently for strictly offline use. The new web integration is experimental and needs end-to-end testing against a real model.

Local AI regression rejects non-UTF-8 requests and exercises the actual Go server in Chromium against a loopback mock Ollama, including model filtering, literal output and explicit navigation. The Linux experiment artifact is gated on this test. No actual model quality claim.

The local AI experiment now has separate Windows and Linux integration jobs. Each packages the matching executable and generated HTML only after its browser-to-mock-server test passes. Linux also runs the Go race detector. To run the Windows experiment after extracting both files into one directory: `./NEXUS-local-ai.exe local serve NEXUS-local-ai.html`, then open the printed address. The ordinary portable EXE remains a separate artifact.

Consolidated the previously separate verified notebook file-save implementation into the local AI integration branch. AI answers can be explicitly transferred into an editable note with model name, question and an unverified-answer label; existing unsaved drafts require confirmation. Direct file save is only offered where the browser supports the picker, with the original download fallback. Integration tests exercise both paths with mocked native picker and Ollama.

Single-file AI executable candidate: CI embeds the generated workspace at build time with `nexus_ai_desktop`. Launching the tagged executable without arguments starts the loopback server and attempts to open the default browser. Keep its console open while using NEXUS; Ctrl+C stops it. Standard untagged Telegram CLI behavior is unchanged. The `local embedded` command skips automatic browser launch for headless tests. CI checks both explicit external HTML and embedded mode after temporarily removing the external HTML. Automatic browser launch itself still needs manual verification; no actual model bundled. The previous verified artifact (59e8ede) requires both files and the documented command.

Unified PDF + AI candidate: the same-origin PDF.js experiment passed its separate CI at 04675ba. This branch integrates those exact modules into the tagged executable. Build with `python portal/build_local_ai.py --pdf-archive pdfjs-dist-6.5.438.tgz` after `npm pack pdfjs-dist@6.5.438 --ignore-scripts`, copy the generated HTML, PDF modules and license into the Go package as in CI, then build with `-tags 'nexus_ai_desktop nexus_pdf'`. The EXE serves only the three embedded PDF assets by exact path and does not upload documents or depend on Ollama for PDF search. CI checks the embedded executable with English and Cyrillic PDF text layers and the existing mock-Ollama workflow. The standard seven-tool portable HTML/EXE remains PDF-free. Integrated candidate is not yet verified; OCR remains absent.

Knowledge retrieval candidate: deterministic lexical search over saved notes, normalized Russian/English tokens, overlapping bounded passages, document-frequency weighting and title weighting. Up to four distinct notes are suggested, with exact source IDs and offsets. Selection starts empty; only explicit checked passages plus the user's question are sent to the local model, within the existing 4000-character request limit. No implicit whole-notebook upload, embedding model, persistent index, semantic guarantee or verified citations. Notebook changes and question edits invalidate selections. The user can save the answer and original context as a note. Unit cases and a 200-note stress fixture were executed directly; browser integration tests are pending.

Knowledge retrieval now deweights common question words by filtering them when informative tokens are present, supports single-digit queries, preserves exact UTF-16 offsets when both chunk edges cross surrogate pairs, and checks the serialized HTTP body against the 20 KiB server limit before sending. Browser regression additionally verifies saved-note edits invalidate previous source selections and no request is sent until the user explicitly chooses sources and asks.

Document-to-AI context candidate: the document search panel adds an explicitly selected result snapshot to the local AI source list. Up to four document fragments are held in memory; they are unchecked by default. File selection index, file name, page when available, line and column are included in the prompt. No full-document upload, and no model request on adding a source. Old fragments remain explicit snapshots, not live file references. The user can clear the list. Combined note/document prompt uses the existing four-source and character limits. Browser integration test checks an unrelated line is never sent. Tests for source metadata executed directly; full integration remains pending.

Context review: the source panel shows the exact prompt before sending, character and serialized-body limits, and individual document-fragment removal. Editing the question or changing the model clears document/source checkboxes (retained document snapshots must be explicitly reselected). Contextual answers are saved with the original user question as the title and the exact submitted context as a separate snapshot. The standard no-context note format is unchanged. Direct tests cover source snapshot retention, bounded response truncation and invalid context. Browser checks compare the preview with the mock model payload and verify re-selection.

Fixed PDF regression observed in CI 47468629317: both document actions shared `.clip-note`, causing the last-button test to click AI instead of notebook. Separate action selectors now distinguish them, and PDF integration tests exercise both actions with page-2 provenance. Combined CI must pass before publishing this revision.

Russian lexical retrieval experiment: conservative inflection-ending reduction for Cyrillic words (minimum four-letter root and RV boundary), with lower weights than exact matches. Inspired by the RV concept documented at https://snowballstem.org/algorithms/russian/stemmer.html; not a full Snowball implementation, lemmatizer or semantic search. Bounded 8192-entry token cache per query; no external dependency. The synthetic 32-query regression compares morphology on/off with identical notes, including six deliberately unrelated queries. These examples are development fixtures, not a held-out real-world accuracy benchmark. Existing source selection and provenance rules remain unchanged.

The AI source panel has an explicit Russian word-form matching toggle (on by default); changing it invalidates note search results and requires new source selection. A browser regression checks exact versus inflection matching on the same saved note. The synthetic benchmark recorded top-1 retrieval of 4/26 relevant queries without inflection matching and 24/26 with it, with all six unrelated queries returning no results in both modes. This is intentionally inflection-heavy development data, not general search accuracy.

Exact contiguous phrase ranking adds bounded weights (60% for title, 100% for passage), retaining word order and negation in 2–8-token phrases without claiming semantic entailment. A mixed 25-query synthetic fixture includes contradictory statements, overlapping vocabulary, English, short roots, unrelated queries, and unsupported cross-language retrieval. Morphological homonyms and cross-language retrieval remain unresolved. The weights were tuned on these development examples, not held-out data.

Semantic retrieval backend candidate: Ollama `/api/embed` batch endpoint (https://docs.ollama.com/api/embed), with explicit model and 1–16 caller-supplied passages. No automatic document/notebook upload, model download, index or UI connection yet. Exact Host/Origin/session-token checks and shared one-request slot apply to `/api/semantic`. Rejects oversized input, malformed vectors, zero norms and incompatible dimensions. Returns only sorted candidate indices and cosine similarity (not confidence). Local Go race tests and vet of the exact rank/input files passed ten repetitions; adapter and HTTP tests are added but need integrated CI. Actual embeddings quality requires a local embedding model benchmark.
