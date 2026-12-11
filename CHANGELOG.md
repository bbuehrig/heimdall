## Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).
Current version: see `internal/version/version.go`.

### 0.0.2 – Search UX, extract-once, and indexing performance

- **Heimdall core / UI**
  - **Suche** moved into the sticky header next to the logo (always visible).
  - Context search: in **Ordner** view (or after searching from there), queries
    default to the current folder via `path_prefix`; toggle **Überall** to widen.
  - Progressive wildcard search via `GET /api/search/stream` (NDJSON): corpus is
    scanned in small batches; hits append into the list as they arrive (no full
    re-render flicker); header hint spinner + scan footer while searching.
  - Soft request timeouts (no chi Timeout response buffering) so streams flush live.
  - `GET /api/search` remains available for non-streaming clients.
- **HUGINN**
  - **Office text extraction** via `internal/extract`: DOCX family, XLSX, PPTX,
    ODT/ODS/ODP (+ flat FOD*), RTF; iWork via Preview.pdf + pdftotext when present;
    legacy DOC/XLS/PPT via optional antiword/catdoc/xls2csv/catppt or LibreOffice.
  - **Extract-once:** cheap plain text stored on the sidecar (`plain_text`) at
    ingest and reused by MUNINN + HUGINN; OCR text persisted before the LLM runs.
  - Leaner OCR: PDF render long-edge 1800px; parallel Tesseract across pages.
  - Large Excel/OCR bodies truncated for Ollama classify (~12k chars); fuller text
    kept for search; filename fallback title when model JSON is weak.
- **MUNINN**
  - Prefers sidecar `plain_text` (avoids re-extracting office files on index).
  - SQLite WAL + incremental sync by `updated_at` (no full rebuild on every drift).
  - Optional folder scope (`path_prefix`) in FTS/LIKE SQL.
  - Glob/`LIKE` wildcard scans batched for progressive streaming.
- **Storage**
  - Sidecar fields `plain_text` / `plain_text_source` for extract-once reuse.
- **Docs**
  - README/API notes for `path_prefix`, `/api/search/stream`, and extract-once.

### 0.0.1 – Initial Heimdall core

- **Brand**
  - Logo set in `brand/` for Heimdall, VAKT, HUGINN, MUNINN, BIFROST, and **SKALD**.
  - Heimdall lockup claim updated to **DOCUMENT INTELLIGENCE** (no “LOCAL”).
  - Palette swatches (`swatch-*.svg`) for Ink / Forest / Terracotta / Paper.
  - Module collaboration diagram (`brand/architecture.svg`) for README.
- **SKALD** (planned)
  - Outbound invoicing: customers, catalog items, tax, number ranges, PDF render,
    XRechnung / ZUGFeRD, e-mail delivery, status workflow.
  - Design constraints: GoBD, retention, immutable invoice docs, corrections,
    and applicable e-invoice mandates.
- **Heimdall core**
  - Local-first document intelligence service with embedded web UI.
  - Claim: **DOCUMENT INTELLIGENCE** (formerly “LOCAL DOCUMENT INTELLIGENCE”).
  - HTTP API for health, documents, versions, file open, search, and on-demand analysis.
  - Version flag (`-version`) and version field on `/api/health`.
  - Web UI: Heimdall logo, file-type icons, click-to-open files, slide-in data drawer
    (outside click / Escape closes), document delete with confirmation.
  - Views: **Aktivität** (chronological stream) and **Ordner** (single-folder browse with
    breadcrumbs from on-disk `relative_path`, plus optional **Spalten** / Miller columns).
  - **Suche** UI calls MUNINN (`GET /api/search?q=`); AND tokens; wildcards (`*`, `?`);
    filters `type:` / `tag:` / `path:`; loading spinner while the query runs.
  - UI poll every 8s only re-renders the document list when content actually changed
    (new/updated/deleted docs, analysis status, titles) — no flicker on idle watches.
  - `DELETE /api/documents/{id}` removes working copy, sidecar and versions.
- **VAKT**
  - Directory watching via fsnotify + polling (NAS-friendly), including subfolders.
  - Automatic ingest and content-hash versioning under `.heimdall/`.
  - Supported types: PDF/images, Microsoft Office (incl. PowerPoint),
    OpenDocument/LibreOffice, Apple iWork (Pages, Numbers, Keynote), text/mail.
- **HUGINN**
  - Ollama provider adapter (local HTTP API, `format=json`).
  - Default vision/text model: `llama3.2-vision:11b`.
  - `doc_type` forced/normalized to English enums (`invoice`, not `rechnung`).
  - **PDF pipeline**
    - Digital PDFs: embedded text via `pdftotext`.
    - Scans: `pdftoppm -scale-to 2200` + **Tesseract** OCR (`deu+eng`).
    - Vision LLM only as OCR fallback (one image per request).
  - Optional `huginn.correct_ocr`: LLM repairs OCR text before classification.
  - **Consistent titles** from `doc_type` + extracted fields, e.g.
    `Rechnung <nr> – <vendor> an <customer>` for invoices.
  - Clear vendor/customer semantics (issuer vs. bill-to).
  - Concurrent analysis dedupe; `scripts/verify-ollama.sh` for local checks.
  - Office binaries are ingested/versioned; content extraction planned next.
- **MUNINN**
  - SQLite FTS5 search index at `.heimdall/muninn/index.db` (pure Go `modernc.org/sqlite`).
  - Indexes title, path, type, tags, extracted fields, summary, and full text / OCR;
    plain-text working copies are indexed even before HUGINN analysis finishes.
  - Prefix wildcards via FTS (`Mega*`); glob wildcards via LIKE (`*suche`, `?`).
  - Kept in sync on VAKT ingest, HUGINN analysis, and document delete; rebuilds on count drift.
  - Event fan-out is non-blocking so HUGINN load cannot stall indexing.
  - Designed for fast queries across tens of thousands of documents (top-N FTS, hydrate hits only).
- **Storage**
  - Filesystem as source of truth; sidecars in `.heimdall/docs/`;
    immutable snapshots in `.heimdall/versions/`.
- **Build & release**
  - Dagger module for tests and cross-builds (macOS, Linux, Windows).
  - GitHub Actions: CI tests on push/PR; tagged `v*` releases publish binaries.
  - Dockerfile (+ Poppler/Tesseract) and `docker compose`.
  - Makefile for local and cross builds.
