# NEXUS workspace quality audit — 2026-12-05

Scope: all 20 existing offline workspace panels, not the original 90-project roadmap. No new panels during this cycle.

## Verified baseline

- `faea27bdf793117f3ce6f54d6acfa8c2755fa90d`: [CI 47511836759](https://github.com/Caprifan2078/NEXUS/actions/runs/47511836759), 10 executed jobs successful; two native Flow jobs skipped (bootstrap, missing source).
- First audit fix `3fff4451852c6e9da858f0e6c2c6d789d55bc3b3`: [CI 47512547620](https://github.com/Caprifan2078/NEXUS/actions/runs/47512547620), 10 executed jobs successful, including source and standalone browser tests on Windows and Linux, embedded AI/PDF tests with mock Ollama. [Verified Windows artifact](https://github.com/Caprifan2078/NEXUS/actions/runs/47512547620/artifacts/15929154922).
- Follow-up `03140f199a90ea2d3ef80974706808250ab86f24`: direct regression checks passed; integrated CI pending at audit writing. No manual real-device/browser screenshot review or real-model quality benchmark claimed.

## Per-panel evidence and remaining gaps

Ratings are engineering review estimates, not measured success percentages: functionality (40), integrity and error handling (25), automated evidence (20), UX/performance (15). Without manual device review, UX is capped at 8. The baseline CI confirms selected test scenarios, not every possible input.

| Tool | Function / integrity / tests / UX | Total | Verified coverage / remaining gap |
|---|---:|---:|---|
| Convert | 28/22/18/7 | 75 | Strict CSV/TSV/flat JSON, exact numbers as text, formula guard, import rollback; JSON null/type distinction not preserved, no XLSX. |
| Rename | 27/23/18/7 | 75 | ZIP CRC, collision checks, Unicode, 64 MiB/1000 file fixtures; copies only, no recursive folder handling or cancel mid-archive. |
| Duplicates | 28/23/18/7 | 76 | Real SHA-256 + byte confirmation, changed-file rejection, cancellation, 1000 files; 64 MiB cap, no near-duplicate/media detection. |
| Integrity | 30/23/18/7 | 78 | Known SHA, missing/new/changed/match, cancellation, 1000 files; no streaming large-file SHA, manifests not signed. |
| Inventory | 26/21/18/7 | 72 | 10000 metadata records, actual browser folder picker; empty/inaccessible folders not captured, no disk allocation metrics. |
| Snapshot diff | 25/22/18/7 | 72 | Recompute totals, 20000 paths; metadata only, cannot prove content changes, empty-root snapshot absent. |
| Document search | 27/21/18/7 | 73 | Literal RU/EN, 4.19M lines, cancellation, DOCX and PDF experiment; 1 MiB/file, one match per line, no OCR or semantic accuracy proof. |
| Notes | 28/20/18/7 | 73 | Merge conflict rollback, exact readback mock and UI export, CRLF preservation; plaintext manual backup, no reliable across-restart autosave. |
| Text diff | 29/23/18/7 | 77 | Exhaustive 3969 pairs, reconstruction; prefix optimization directly checked; 2000-line cap, no inline character diff. |
| Text workbench | 28/22/18/7 | 75 | Unicode, transforms, stats-only exact raw download; LF conversion deliberate for line operations, no batch or linguistic word segmentation. |
| JSON | 30/23/18/7 | 78 | Exact numeric lexemes, duplicate-key rejection, depth/output caps; no tree edit/schema validation. |
| Regex | 27/21/18/7 | 73 | Worker deadline/cancel/recovery, Unicode, match cap; no replacement, native regex memory not fully bounded. |
| Encoding | 29/23/18/7 | 77 | 4000 Unicode roundtrips, strict decode and CRLF reverse; text only, not encryption/binary codec. |
| Table profile | 31/21/18/7 | 77 | Missing/duplicate, numeric statistics, quartiles/histogram, 240000-cell fixture; approximate arithmetic, no correlation/XLSX. |
| Decimal | 32/24/18/7 | 81 | BigInt exact rationals, 7380 rounding cases directly checked previously; no powers/roots or financial rules. |
| Table diff/join | 30/22/18/7 | 77 | Exact composite keys, 40000 input rows, inner/left/full joins, CSV formula guard; header-only support added in follow-up, no many-to-many or XLSX. |
| Dates | 30/23/18/7 | 78 | Gregorian leap rules, 1M workday shift, overrides; no official holiday calendar/legal deadlines. |
| UUID | 28/23/18/7 | 76 | v4/v7 masks, deterministic 40000 IDs, duplicate list, physical line numbers fixed; no global uniqueness guarantee or other generation versions. |
| Colors | 28/22/18/7 | 75 | sRGB conversions and contrast thresholds, 5000 seeded checks; no opacity/gradient/image analysis or complete accessibility audit. |
| Images | 25/19/18/7 | 69 | Real PNG/JPEG/WebP browser roundtrip, alpha/white background, 6000 mutated header fixtures; no batch/crop/animation, native codec risk, 16 MP cap. |

## Fixed during audit

1. Shared transactional text import across six file inputs: source text retained until actual edit, import failure retains prior data, stale read invalidation. Converter/profile preserve CRLF inside quoted CSV cells; text stats export retains BOM and line endings. JSON stats preserve CRLF (UTF-8 BOM is stripped by decoder intentionally). Reverse encoding and note editing retain unchanged field text.
2. UUID physical line provenance and strict 36-character syntax. Text transformations reject isolated surrogate code units.
3. Routing: word count, HEX color, CSV row duplicates, unsupported raster/PDF intersections. 86 examples + 2197 generated combinations passed.
4. Header-only comparison and join support: 6 direct checks, converter default remains strict.
5. Text diff common prefix: 3969 exact old/new comparisons plus one 2000-line case. DP matrix 4,004,001 -> 40,401 cells for 1800 equal leading lines (~99x smaller, not a general speed guarantee).
6. CI policy candidate: main pushes, PR updates and manual dispatch, not duplicate push+PR matrices. Baseline 10 jobs consumed 551 aggregate job-seconds in one run; duplicate runs waste comparable capacity. No tests removed.
7. Catalog audit checks all 20 panel IDs, eight matching inventories, HTML ID uniqueness, script order, source/test registration, explicit browser scenarios and routing. Direct source check passed; native CI gate pending.

## Prioritized next quality work

P1: durable local notebook recovery with explicit user-controlled file and fault tests; large-file streaming hash/ZIP; empty folder snapshot workflow; end-to-end file import cancellation and memory limits; real model/Windows device checks. P2: image batch/crop and metadata verification, browser accessibility and visual comparison, XLSX only after a bounded parser and interoperability fixtures. No release-ready claim until new CI and manual checks. Do not equate 20 panels to 20 of the original 90 projects. Main remains unchanged.
