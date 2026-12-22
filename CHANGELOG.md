## Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).
Current version: see `internal/version/version.go`.

### 0.5.2 – HUGINN quality for filed mail

- **Parsed `.eml` analysis**
  - `.eml` files are parsed into From, Subject, date, decoded body, and
    attachment names. Raw transport headers and base64 payloads stay out of
    search and classification. Older sidecars that still hold raw RFC822 text
    are re-extracted on ingest or re-analyze.
- **Invoice and receipt titles**
  - Titles pick up letterhead vendors, invoice or receipt numbers (including
    numbers on the next line), and German month dates such as `6. Dezember 2026`.
    German invoices keep a German title, for example
    `Rechnung HAFVEN-28751 – Hafven GmbH & Co. KG`.

### 0.5.1 – Mail handbook screenshots

- **Handbook screenshots**
  - Both user guides now include Mail receipts, the rule journal, IMAP
    mailbox settings, and mail-rule settings. Demo screenshots use fake
    Nordlicht data only (`docs/images/15`–`18`; regenerate via seed + capture
    scripts against `:8788`). Recaptured folder, search, archive, help,
    settings, and SKALD shots show **Mail** in the left navigation.

### 0.5.0 – IMAP mail ingest

- **IMAP mail ingest**
  - Settings → E-mail: one or more IMAP mailboxes and NAS folders.
  - Missing IMAP folders are created, including parent folders and the server's
    `INBOX.` namespace when required.
  - Mail text is decoded for legacy charsets such as ISO-8859-1. HTML mail is
    shown formatted. PDF attachments preview even when the server sends
    `application/octet-stream`.
  - **Mail → Receipts** lists only mails that the AI recognizes as receipts
    or invoices. Signature images, profiles, contracts, and intermediary mail
    stay out of that list and remain in the inbox unless a rule applies.
    A green check saves the files under `year/month`, moves the mail to the
    IMAP folder **Belege**, and lists the action in the journal. A red cross
    leaves the mail in the inbox. Yes and no train later recognition.
  - The journal lists applied mail rules and confirmed receipts. The Mail
    column is wide; rule and result share one column. A filing rule
    saves the mail on the NAS, sets a green Apple Mail flag in the inbox, and
    does not move it. A delete rule moves the mail to the server IMAP trash /
    bin (`\Trash`, or common names such as Trash, Gelöscht, Papierkorb).
    A click on the subject opens the mail in the default mail program through
    the Message-ID.
  - Mail rules can match sender, domain, subject, and body. They run on fetch
    and through **Apply rules**, before receipt detection, without calling the
    AI. A rule files mail into a NAS folder, moves it to the trash folder, or
    only writes the result to the journal. Intermediary mail is filed only when
    a matching rule exists.

### 0.4.1 – SKALD replacement invoice

- **Replacement invoice**
  - After storno, a cancelled invoice can open an editable draft. Approve
    assigns `{number}-2` (or the next free suffix) without using the regular
    number series. Lines and unlocked time entries come from the original.
    An open draft or still-active replacement is reused.
- **Documentation**
  - EN/DE handbooks and README: invoice e-mail (customer templates, compose
    dialog, SMTP), cancelling with storno `{number}-S`, and replacement
    invoice `{number}-2`. Handbook screenshots refreshed.

### 0.4.0 – SKALD e-mail, SMTP settings, and dunning

- **Invoice e-mail**
  - Optional **Send by e-mail** on the draft. After approve the compose dialog
    opens with recipient, subject, text, and PDF/A + XML attachments. Send mails;
    Cancel discards. Nothing is sent automatically.
  - Customers can store invoice recipient, subject, and body with variables such
    as `{{invoice_number}}` and `{{period}}` (e.g. Oktober 2026).
- **SMTP**
  - Global setting under **Settings → E-mail** (host, port, user, password,
    from address, optional from name), stored in `.heimdall/smtp_settings.json`.
  - `config.yaml` `smtp` (or legacy `skald.smtp`) remains the fallback until saved.
  - The SMTP envelope uses the from address; a display name without `@` is not
    sent as MAIL FROM.
- **Dunning**
  - Overdue invoices with an open amount can issue **Zahlungserinnerung**,
    **1. Mahnung**, and **2. Mahnung** in that order. Each letter is its own PDF
    under the invoice output folder; the frozen invoice PDF/XML stay unchanged.
    Letters name a new 7-day deadline. Nothing is sent automatically.
  - After a letter is issued, the last stage appears under **Due** in the list.
- **Invoice editor**
  - Actions are grouped: Document, Send, Payment, Dunning, Correction.
    Issued dunning PDFs stay in the dunning list, not as extra toolbar buttons.
  - Approved invoices keep the frozen PDF view and drop the **Preview PDF** button.
- **Documentation**
  - EN/DE handbooks and README: e-mail compose, global SMTP, dunning, grouped
    editor actions. Handbook screenshots refreshed.

### 0.3.2 – SKALD filters, overdue work list, payment terms

- **SKALD UI**
  - Invoice list filters: All / Draft / Open / Overdue / Paid / Cancelled.
  - Overdue work list: **Due** column with days remaining or overdue, banner
    with count and open amount; Open/Overdue sorted by due date. Overdue is
    computed when the list opens. Drafts, paid, and cancelled invoices are not
    marked overdue. Missing due dates on frozen invoices fall back to the
    issue date (same as the PDF).
  - Payment terms set **Due** = invoice date + days. Presets 7 / 14 / 30, or
    any other day count. Optional on customer and project (project overrides
    customer). Default **7 days** when neither is set. Editable on the draft.
- **Documentation**
  - EN/DE handbooks and README: filters, due date, overdue rules, payment terms.
  - Handbook screenshots refreshed.

### 0.3.1 – SKALD list icons and handbook legend

- **SKALD UI**
  - Invoice list: compact status icons (draft / approved / sent / paid /
    cancelled + overdue) with short labels; open/edit as icon actions;
    delete only in the editor.
  - Shared row icon actions across lists (customers, projects, articles, time):
    edit / open / invoice-from-project; timer controls unchanged as icons;
    delete stays in edit drawers (`btn-danger`).
  - Primary “New …” toolbar buttons aligned across SKALD tabs.
- **Documentation**
  - EN/DE handbooks: icon legend for list status and actions under Invoices.
  - Screenshots refreshed for the new list chrome (`01`–`14`).

### 0.3.0 – SKALD outbound invoicing

- **HUGINN**
  - Provider **Kronk** (OpenAI-compatible HTTP on `:11435`) alongside Ollama;
    `huginn.provider: kronk|ollama`, `kronk_url` / optional `kronk_api_key`.
  - Example defaults: Qwen2.5-VL (vision) + Qwen3-1.7B (text) via Kronk catalog.
- **SKALD**
  - Outbound invoices: customers, articles, seller profile, number series under
    `.heimdall/skald/` (JSON).
  - Draft → approve workflow; approved invoices are immutable; corrections via
    credit notes. Status: draft / approved / sent / paid / cancelled.
  - On approve: allocate number, write **PDF/A-3 with embedded ZUGFeRD** plus
    extracted **XRechnung CII XML** under configurable output folder (default
    `Ausgangsrechnungen/`, Settings or `skald.output_dir`) so VAKT versions them.
  - Separate number series for **invoices**, **articles**, and **services**.
  - Time tracking / tasks, projects with budgets, invoice-from-times; payment
    dialog (partial or full); PDF-first invoice editor.
  - UI view **Rechnungen / Invoices** with tabs invoices / time / projects /
    customers / articles; download PDF/XML; optional SMTP send.
  - API under `/api/skald/*`; config `skald.enabled` / `output_dir` / `smtp`.
- **UI**
  - Language picker moved into **Settings**; health status in a bottom-right
    status bar; type filter chips above search; Settings reorganized (Archive /
    Invoicing with subtabs).
  - **Contextual Help**: Help opens the handbook at the section for the current
    view (Folders/Latest, Archive, Invoices, Search, Settings).
  - Side-nav **Activity** removed; chronological files live under
    **Folders → Latest / Neueste** (legacy UI state migrates automatically).
    Folder chrome order: **Contents | Columns | Latest** (default Contents).
  - App chrome: header and left nav stay fixed; only the main pane scrolls.
  - Header search (Everywhere) also finds SKALD invoices, customers, projects,
    articles, tasks, and time entries; click opens the matching Rechnungen panel.
- **Documentation**
  - EN/DE handbooks: Overview → Folders (AI/OCR) → Archive → Invoices →
    Search → Settings → Install; detailed SKALD lifecycle and time billing.
  - Screenshots `01`–`14` (folder modes + SKALD); regenerate via
    `scripts/seed-docs-demo-data.py` + `scripts/capture-docs-screenshots.py`.
  - Module architecture diagram: SKALD is an active solid path (BIFROST remains
    planned/dashed).

### 0.2.0 – MUNINN Archive

- **MUNINN Archive**
  - Soft-flag `archived` on the document sidecar; Activity and Folders show
    **active docs only**; archived docs appear solely in the **Archive** view.
  - Physical move under `muninn.archive_dir` (default `Archiv/`); unarchive
    restores `pre_archive_path`. Versions stay in `.heimdall/versions`.
  - API: `POST /api/documents/{id}/archive` · `…/unarchive`; list filter
    `?archived=0|1|all`; search token `archived:yes|all`.
  - UI: **Archive** view, drawer Archive/Restore, archived badge.
  - **Archive rules** (age + type): `muninn.archive_rules` / Settings UI;
    age from extracted date else `created_at`. Preview/apply API + Archive
    buttons; optional `auto_archive` timer (`auto_archive_every`, default 24h).
  - **Settings** drawer edits rules / auto-archive / folder; persisted to
    `.heimdall/archive_settings.json` (`GET`/`PUT /api/settings/archive`).
  - Type filter chips under search use a fixed **5×2 grid** (smaller labels).
- **Documentation**
  - EN/DE handbooks, README, and `config.example.yaml` cover archive + settings.
  - Handbook screenshots include **Archive** and **Settings**
    (`docs/images/06-archive.png`, `07-settings.png`; regenerate via seed + capture scripts).

### 0.1.1 – HUGINN hardening, richer types, analysis progress

- **HUGINN hardening**
  - Deterministic field enrichment (IBAN, invoice number, amount, date, currency)
    when the model leaves gaps; doc_type keyword heuristics.
  - Structured metadata (`Typ:`, `VendorRef:`, `Seriennummer:`) and filename
    hints override false invoice classifications (e.g. Angebot/Notiz/Memo).
  - Stronger amount normalization (`17,493,00€` → `17493.00`); prefer serial
    numbers over `#NNNN` document indices.
  - One classification retry on low confidence / incomplete invoice fields /
    parse weakness; keep the stronger of both passes (no longer retries every
    confident `other`).
  - Broader `doc_type` / language normalization; confidence calibration from
    filled fields.
  - Tesseract: prefer `deu+eng` first, then up to 6 installed packs; README
    documents language packs for TR/UK/RO/SV/AR/EL/….
  - `scripts/huginn-quality.py` samples live API accuracy vs bench filename hints.
  - `POST /api/huginn/reenrich` (and `…/analyze?enrich=1`) re-applies heuristics
    without an LLM call — useful after enrich rule upgrades.
  - Real-world DE business filenames (CV, Bescheid, Kontoauszug, Angebot,
    Kündigung, Leasingvertrag, …) always win over model guesses — also when
    plain text is empty; reject garbage amounts/IBANs/invoice numbers
    (`BRUTTO`, `10/2016`, `PS880ZERTIFIZIERT`); skip website/decorative images
    in HUGINN; watch ignores `**/website/**`.
  - Echtdata pass: Tipps/Rundschreiben → `other` (not `tax`); SEPA-Mandate →
    `other`; IT-Haftpflicht Police/Antrag/Bedingungen → `contract`; Elster
    Aktivierung / Vollmacht / Preisanpassung / VVG-Mitteilung via filename;
    scrub stale Kontoauszug-/Rechnung-/Bescheid-titles after type demotion.
- **Document types & titles**
  - Extended `doc_type` enum (still English, fixed set):
    `invoice` · `receipt` · `contract` · `letter` · `email` · `id` ·
    **`bank`** · **`recruiting`** · **`tax`** · `other`.
  - `bank` = Kontoauszug / bank statement (short name; `bank_statement` still
    accepted and normalized).
  - `recruiting` = CV / Lebenslauf / Kandidatendeckblatt / Bewerbung.
  - `tax` = Bescheid, Steuererklärung, Voranmeldung, Finanzamt (accountant
    invoices for tax prep stay `invoice`; advisor tip sheets stay `other`).
  - Better titles/tags for Kontoauszüge, Gewerbean-/abmeldungen, Quittungen,
    Recruiting-Deckblätter, and letters/tax docs with `Thema:`/`Betreff:`.
  - UI badge fallback for missing `doc_type` is **`unknown`** (not an analysis
    enum; was previously shown as `ready`).
- **UI – analysis progress**
  - Header progress bar shows **completed / total** (`huginn.done` /
    `huginn.total` via `/api/health`), not worker count (`active≈1`) vs queue
    depth.
  - Batch counter advances as each document leaves `NeedsAnalyze`; queue growth
    mid-run raises `total`.
  - Health poll every 1s; document list refreshes while the queue is busy.
- **UI – session continuity**
  - Default view is **Folders** (not Activity).
  - Last view, folder path, Contents/Columns mode, search query, and search
    scope are restored from `localStorage` after reload or Heimdall restart.
- **UI – localized document types**
  - Badges and the info drawer show `doc_type` in the UI language
    (DE: Steuer, Rechnung, …); hover / drawer keep the English key.
  - Header **type chips** toggle `type:tax` / `type:invoice` / … (English
    keys only) without typing the filter by hand.
- **Documentation**
  - Bilingual **user handbooks** (usage-first; install/config as one chapter):
    [`docs/en/USER_GUIDE.md`](./docs/en/USER_GUIDE.md) and
    [`docs/de/BENUTZERHANDBUCH.md`](./docs/de/BENUTZERHANDBUCH.md),
    with UI screenshots under [`docs/images/`](./docs/images/)
    (synthetic demo data only, not live customer files).
  - Guides are embedded and open from the UI via **Help** / **Hilfe**
    (`GET /api/docs/{lang}`); screenshots at `/docs/images/…`; DE/EN switch
    in the help drawer.
  - Search examples use English `type:` keys (`type:tax`, not localized
    `type:steuer`); DE empty-search prompt matches.
  - Cursor rule keeps CHANGELOG, README, and both guides in sync on behaviour
    changes.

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
