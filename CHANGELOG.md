## Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).
Current version: see `internal/version/version.go`.

### 0.1.0 – Initial Heimdall core

- **Brand**
  - Logo set in `brand/` for Heimdall, VAKT, HUGINN, MUNINN, BIFROST, and **SKALD**.
  - Palette swatches (`swatch-*.svg`) for Ink / Forest / Terracotta / Paper.
  - Module collaboration diagram (`brand/architecture.svg`) for README.
- **SKALD** (planned)
  - Outbound invoicing: customers, catalog items, tax, number ranges, PDF render,
    XRechnung / ZUGFeRD, e-mail delivery, status workflow.
  - Design constraints: GoBD, retention, immutable invoice docs, corrections,
    and applicable e-invoice mandates.
- **Heimdall core**
  - Local-first document intelligence service with embedded web UI.
  - Claim: **LOCAL DOCUMENT INTELLIGENCE**.
  - HTTP API for health, documents, versions, file open, and on-demand analysis.
  - Version flag (`-version`) and version field on `/api/health`.
  - Web UI: Heimdall logo, file-type icons, click-to-open files, slide-in data drawer
    (outside click / Escape closes), document delete with confirmation.
  - Views: **Aktivität** (chronological stream) and **Ordner** (single-folder browse with
    breadcrumbs from on-disk `relative_path`, plus optional **Spalten** / Miller columns).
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
- **Storage**
  - Filesystem as source of truth; sidecars in `.heimdall/docs/`;
    immutable snapshots in `.heimdall/versions/`.
- **Build & release**
  - Dagger module for tests and cross-builds (macOS, Linux, Windows).
  - GitHub Actions: CI tests on push/PR; tagged `v*` releases publish binaries.
  - Dockerfile (+ Poppler/Tesseract) and `docker compose`.
  - Makefile for local and cross builds.
