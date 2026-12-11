## Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).
Current version: see `internal/version/version.go`.

### 0.1.0 – Multilingual UI

- **UI languages**
  - In-app locale switcher (**23 locales**): DE, EN, NL, FR, ES, PT, IT, EL, DA,
    SV, PL, RU, UK, CS, HU, RO, TR, AR, ZH, JA, KO, HI, NE.
  - Preference via language picker + `localStorage`; browser locale fallback
    (`fr-BE`/`nl-BE` → FR/NL). Arabic sets `dir=rtl`.
- **HUGINN titles / OCR**
  - Document title labels and “to”-words for all UI languages.
  - Broader Tesseract preference list (incl. `ukr`, `ron`, `swe`, `tur`, `ara`,
    `ell`).

### 0.0.2 – Search, extract-once, desktop open, and versions

- **HUGINN models**
  - Separate Ollama `text_model` (default `llama3.2:3b`) for classification / OCR
    correction from plain text; `vision_model` (default `llama3.2-vision:11b`) only
    for image/scan OCR fallback. Config: `huginn.text_model` / `huginn.vision_model`.
- **Desktop open (native Heimdall)**
  - **Mit App öffnen** (`POST /api/documents/{id}/launch`): row click opens the
    working file in place. macOS: Microsoft Office → LibreOffice → Finder; clears
    quarantine/MoTW so Save stays on the NAS path. Office formats handed only to
    Pages/Numbers are refused with a warning (no round-trip). Linux: LibreOffice /
    `xdg-open`. Windows: `start` + MoTW clear.
  - **Im Dateimanager zeigen** (`POST /api/documents/{id}/reveal`): Finder /
    Explorer / FreeDesktop select.
  - Drawer **Download** (`GET …/file`, `Content-Disposition: attachment`).
- **Versions**
  - Drawer list with timestamp, size, hash (icon actions): download snapshot,
    open historical copy in app, restore onto the working path.
  - API: `GET/POST …/versions/{n}/file|launch|restore`.
- **Search / UI**
  - **Suche** in the sticky header; optional folder scope (`path_prefix`) from
    Ordner view; **Überall** to widen.
  - Progressive wildcard search via `GET /api/search/stream` (NDJSON, append-only
    hits, hint spinner); soft timeouts so streams flush live.
- **HUGINN extraction**
  - Office text via `internal/extract` (DOCX/XLSX/PPTX, ODF, RTF, legacy tools).
  - **iWork** (Pages/Numbers/Keynote): Preview.pdf → macOS app export →
    `preview.jpg` Tesseract OCR (+ light IWA string scrape).
  - **Extract-once** `plain_text` on sidecar; leaner parallel OCR; classify text
    truncated (~12k chars) with filename title fallback.
- **MUNINN**
  - Prefers sidecar `plain_text`; SQLite WAL + incremental sync; `path_prefix`;
    batched LIKE for streaming search.
- **Docs**
  - README/API notes for launch/reveal/versions, `path_prefix`, stream search,
    extract-once, dual models.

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
