# Heimdall

**DOCUMENT INTELLIGENCE**

<p align="center">
  <img src="brand/heimdall-logo.jpg" alt="Heimdall logo" width="280" />
</p>

Heimdall is a local-first document intelligence system. Documents stay on the filesystem (local disk or NAS). Heimdall watches folders, versions files, and analyzes them with local LLMs (text + vision via **Kronk** by default, or Ollama).

Brand assets (core + modules): [`brand/`](./brand/).

## Documentation

| Language | Guide |
|----------|--------|
| English | [`docs/en/USER_GUIDE.md`](./docs/en/USER_GUIDE.md) — usage handbook |
| Deutsch | [`docs/de/BENUTZERHANDBUCH.md`](./docs/de/BENUTZERHANDBUCH.md) — Benutzerhandbuch |
| Screenshots | [`docs/images/`](./docs/images/) (`01`–`18`, incl. folder modes, Mail, and SKALD) |
| In the app | **Help** / **Hilfe** (contextual DE/EN guides + screenshots) |

Index: [`docs/README.md`](./docs/README.md). Changelog: [`CHANGELOG.md`](./CHANGELOG.md).  
Guides focus on **using** the UI; this README covers install, API, and operations.  
Keep CHANGELOG, README, and both guides updated together when behaviour changes.

## Modules

| Module | Role |
|--------|------|
| **Heimdall** | Core, HTTP API, embedded web UI |
| **VAKT** | Directory watch, ingest, content-hash versioning |
| **HUGINN** | OCR, classification, tagging, stable titles (via Kronk or Ollama) |
| **MUNINN** | Full-text search index (SQLite FTS5) + document archive (soft-flag + move to `Archiv/`) |
| **BIFROST** | DATEV & integrations (planned) |
| **SKALD** | Outbound invoicing: PDF/A ZUGFeRD + XRechnung XML |
| **Post** | IMAP inbox: receipt confirmation list, mail rules, rule journal, green flag on filed rule mail |

### How the modules work together

<p align="center">
  <img src="brand/architecture.svg" alt="Heimdall module architecture: filesystem to VAKT to sidecars, Heimdall core UI/API, HUGINN analysis, MUNINN search, and SKALD outbound invoicing" width="860" />
</p>

1. **VAKT** watches `watch.paths` (fsnotify + poll), ingests new/changed files, and writes sidecars + immutable snapshots under `.heimdall/`.
2. **Heimdall core** serves the HTTP API and UI on top of that store (list, launch in default app, reveal in file manager, re-analyze, delete).
3. **HUGINN** consumes ingest events: digital PDF text via Poppler, scans via Tesseract (vision LLM fallback), parsed `.eml` (From, Subject, body, attachment names), then classification/titles through a dedicated text model (Kronk OpenAI API or Ollama). Invoice and receipt titles use letterhead vendor, invoice number, and date when present.
4. **MUNINN** maintains a derived SQLite FTS5 index (`.heimdall/muninn/index.db`) for fast search at tens of thousands of documents; incremental sync on startup, updated on ingest/analyze/delete. Plain text is extracted once onto the sidecar and reused for index + classification.
5. **SKALD** creates outbound invoices (PDF/A ZUGFeRD + XRechnung XML), writes them under `Ausgangsrechnungen/` (or `skald.output_dir`) so VAKT versions them like any other document; master data lives under `.heimdall/skald/`.
6. **Post** fetches configured IMAP inboxes, lists AI-recognized receipts for confirmation, applies mail rules, and journals the actions.
7. **BIFROST** (planned) exports/integrations (DATEV, …).

### SKALD — outbound invoicing

SKALD is the composing counterpart to HUGINN’s inbound analysis: customers, line items, tax, PDF/A layout, and structured e-invoices. Approved invoices are immutable (GoBD-oriented); corrections use storno. Master data lives under `.heimdall/skald/`.

| Function | Description |
|----------|-------------|
| Kundenverwaltung | Address, VAT ID, optional payment terms (JSON under `.heimdall/skald/customers/`) |
| Artikel und Leistungen | Reusable invoice line items |
| Rechnungserstellung | Free lines or articles; quantities, unit prices, discounts; due date from payment terms |
| Zahlungsziel | Days on the draft; optional on customer/project (project wins); default 7 days |
| Steuerlogik | Rates and EN 16931 categories (S/Z/E/AE) |
| Nummernkreise | Invoice, article, and service series (`{prefix}-{yyyy}-{####}` / `{prefix}-{####}`) |
| Zeiten / Projekte | Tasks with timer; bill unbilled time; project budgets; optional project payment terms |
| PDF/A + ZUGFeRD | Human-readable PDF/A-3 with embedded CII |
| E-Rechnung XML | Same CII extracted beside the PDF for pure XRechnung exchange |
| Versand | Download always. Optional **Send by e-mail** on the draft. After approve the compose dialog opens with recipient, subject, text, and PDF/A + XML. Send mails; Cancel discards. Customer templates use variables such as `{{invoice_number}}` and `{{period}}`. Global SMTP under Settings → E-mail |
| Statusverwaltung | Draft → approved → sent / paid (partial payments) / cancelled. Overdue from the due date. Storno `{number}-S` cancels the original. Replacement invoice `{number}-2` after storno |
| Mahnwesen | Overdue invoices: Zahlungserinnerung, then 1. Mahnung, then 2. Mahnung as own PDFs |

UI: side-nav **Rechnungen / Invoices**. Config: `skald` in [`config.example.yaml`](./config.example.yaml).

## Web UI

Open [http://127.0.0.1:8787](http://127.0.0.1:8787) after start.

The UI is multilingual (language picker in **Settings**): German, English, Dutch,
French, Spanish, Portuguese, Italian, Greek, Danish, Swedish, Polish, Russian,
Ukrainian, Czech, Hungarian, Romanian, Turkish, Arabic, Chinese, Japanese,
Korean, Hindi, and Nepali. Preference is stored in `localStorage` and falls back
to the browser locale (`fr-BE`/`nl-BE` → French/Dutch).

| View / action | Behavior |
|---------------|----------|
| **Ordner → Inhalt** (default) | Browse one folder at a time; breadcrumbs + `..` match on-disk paths; last folder/view restored after reload |
| **Ordner → Spalten** | Miller columns along the path (context without a full tree) |
| **Ordner → Neueste** | Chronological file list (active documents only) |
| **Archiv** | Shelved documents; archive moves the file under `Archiv/`; rules by age+type (`muninn.archive_rules`, optional auto) |
| **Post** | IMAP inbox fetch; AI receipt and invoice list with yes/no filing; mail rules; journal of applied rules and confirmed receipts; green Apple Mail flag on filed rule mail |
| **Rechnungen** | SKALD: invoices, time/tasks, projects, customers, articles; draft/approve; PDF/A+XML; e-mail compose; list filters, overdue work list, dunning PDFs; storno and replacement invoice |
| **Suche** | Header search (MUNINN FTS5 + SKALD entities when Everywhere); type chips **above** the field; optional folder scope; `archived:yes` |
| **Einstellungen** | Language; Archive rules; E-mail (SMTP and IMAP mailboxes); Invoicing (seller, layout, number series, output folder, CSV) |
| **Hilfe** | Embedded handbook; opens at the section for the current view |
| Status bar | Bottom right: online / version / model |
| Search loading | Spinner + status text while the query is in flight |
| Type badges | Localized labels in the UI language; English `doc_type` key on hover / in the info drawer |
| Row click / Mit App öffnen | In-place editor (`POST …/launch`: macOS Word/Excel/LibreOffice, else Finder; Linux LibreOffice/xdg-open; Windows start). Office→Pages/Numbers alone is refused with a warning |
| Im Dateimanager zeigen | Selects file in Finder/Explorer (`POST …/reveal`) |
| Info icon | Slide-in data drawer with version history (timestamp, open, restore) |
| Download | Serves/downloads working file via HTTP (`GET …/file`) — drawer only |
| Delete | Confirmed `DELETE` removes working copy, sidecar, and versions |
| Polling | Every ~8s; the list re-renders only when document content actually changed |

Search tokens are AND-combined. Wildcards: `Mega*` (prefix, FTS), `*suche` / `a?cme` (glob via LIKE). Optional filters: `type:tax` / `type:invoice` (English type keys), `tag:steuer`, `path:rechnungen`. Umlauts are folded (`ä`↔`ae`). Drive-wide search also matches SKALD invoices, customers, projects, articles, tasks, and time entries (`type:customer` / `type:rechnung` etc.). Folder scope stays file-only. The claim in the product UI is **DOCUMENT INTELLIGENCE**.

## Requirements

- Go 1.25+ for local builds with `GOTOOLCHAIN=local` (module targets Go 1.25+)
- MUNINN search uses embedded SQLite FTS5 via pure-Go `modernc.org/sqlite` (no CGO); WAL + incremental sync
- Optional: [Kronk](https://github.com/ardanlabs/kronk) (default HUGINN provider) or [Ollama](https://ollama.com) for local LLM analysis
- Optional: Poppler (`pdftotext`, `pdftoppm`) for PDF text/render
- Optional: Tesseract (+ language packs; see HUGINN section) for scanned PDF OCR
- Optional: `antiword` / `catdoc` / `xls2csv` / `catppt` or LibreOffice for legacy Office binaries
- Optional: [Dagger](https://dagger.io) CLI for reproducible builds/CI
- Optional: Docker / Docker Compose for container runs

## Quick start (native)

```bash
cp config.example.yaml config.yaml
# edit watch paths / huginn settings as needed
go run ./cmd/heimdall -config config.yaml
# or: make build && ./build/heimdall -config config.yaml
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787).

Drop documents into `./data` (or the path configured under `watch.paths`). VAKT will ingest and version them under `.heimdall/`.

```bash
heimdall -version
```

## Docker

### Build & run with Compose

```bash
cp config.docker.yaml config.yaml   # optional local override
mkdir -p data
docker compose up --build
```

UI: [http://127.0.0.1:8787](http://127.0.0.1:8787)

The image listens on `0.0.0.0:8787`, stores documents in the `/data` volume (mapped to `./data`), and includes Poppler + Tesseract for PDF text/OCR.

### Plain Docker

```bash
docker build --build-arg VERSION=0.0.1 -t heimdall:0.0.1 .
docker run --rm -p 8787:8787 \
  -v "$PWD/data:/data" \
  -v "$PWD/config.docker.yaml:/app/config.yaml:ro" \
  --add-host=host.docker.internal:host-gateway \
  heimdall:0.0.1
```

### LLM from inside Docker

Heimdall talks to the LLM over HTTP. Typical setups:

| Setup | Config |
|-------|--------|
| Kronk on the host (Compose/Desktop) | `huginn.kronk_url: http://host.docker.internal:11435` |
| Ollama on the host | `huginn.provider: ollama`, `ollama_url: http://host.docker.internal:11434` |
| Ollama Compose service (uncomment in `docker-compose.yml`) | `ollama_url: http://ollama:11434` |
| Native Heimdall + local Kronk / Ollama | `http://127.0.0.1:11435` / `:11434` |

`config.docker.yaml` already defaults to `host.docker.internal` for the LLM URL — point it at Kronk or Ollama as needed.

## Install & configure AI clients (HUGINN)

HUGINN does **not** embed a model. It calls an external LLM over HTTP (adapter pattern).

| Provider | Default port | Notes |
|----------|--------------|--------|
| **Kronk** (default in `config.example.yaml`) | `11435` | Go model server on llama.cpp; OpenAI-compatible API; Metal/CUDA/Vulkan/ROCm |
| **Ollama** | `11434` | Still supported via `huginn.provider: ollama` |

HUGINN uses **two** models in either case:

- **Text** — classification, titles, optional OCR correction (office / pdf-text / Tesseract output)
- **Vision** — only as OCR fallback when Tesseract is unavailable or insufficient

### A. Kronk (recommended)

1. Install: macOS/Linux `brew install ardanlabs/kronk/kronk` (see [ardanlabs/kronk](https://github.com/ardanlabs/kronk) for Windows/packages).
2. Native libs + models (once):

```bash
kronk libs --local
kronk model pull ggml-org/Qwen2.5-VL-3B-Instruct-Q8_0 --local   # vision
kronk model pull unsloth/Qwen3-1.7B-Q4_K_M --local               # text
kronk server start --detach --authorization-mode=open --processor=metal   # Linux GPU: cuda / vulkan / …
```

API: [http://127.0.0.1:11435](http://127.0.0.1:11435). List models: `kronk model list --local`.

| Role | Model id | Notes |
|------|----------|--------|
| Text | `unsloth/Qwen3-1.7B-Q4_K_M` | Fast JSON classification |
| Vision | `ggml-org/Qwen2.5-VL-3B-Instruct-Q8_0` | Scan/image OCR fallback (GGUF + mmproj) |

3. Heimdall config:

```yaml
huginn:
  enabled: true
  provider: kronk
  kronk_url: "http://127.0.0.1:11435"
  # kronk_api_key: ""   # only if Kronk auth is enabled
  vision_model: ggml-org/Qwen2.5-VL-3B-Instruct-Q8_0
  text_model: unsloth/Qwen3-1.7B-Q4_K_M
  timeout: 180s
  max_pages: 5
  workers: 1
```

Keep Kronk and Heimdall on the same machine for best latency (Metal on Apple Silicon when `--processor=metal`).

### B. Ollama (alternative)

```bash
# install from https://ollama.com — then:
ollama serve
ollama pull llama3.2:3b
ollama pull llama3.2-vision:11b
./scripts/verify-ollama.sh
```

```yaml
huginn:
  enabled: true
  provider: ollama
  ollama_url: "http://127.0.0.1:11434"
  vision_model: llama3.2-vision:11b
  text_model: llama3.2:3b
```

| Role | Model | Notes |
|------|--------|--------|
| Text | `llama3.2:3b` | Fast JSON classification |
| Vision | `llama3.2-vision:11b` | Scan/image OCR fallback |
| Vision alt | `llava` / `qwen2.5vl` | Weaker / good alternatives |

### 4. PDF support

```bash
# macOS
brew install poppler
# Debian/Ubuntu
sudo apt-get install -y poppler-utils
```

The Docker image already includes Poppler (`pdftotext` + `pdftoppm`).

HUGINN PDF pipeline:

1. **Digital PDFs** — extract text with `pdftotext` (fast, accurate)
2. **Scans** — render with `pdftoppm -scale-to 1800`, then **Tesseract OCR**
3. **Fallback** — if Tesseract is missing/weak, page-by-page vision OCR, then LLM classification
4. **Classify** — text model JSON; heuristic field fill (IBAN, amounts, …); one retry when confidence is low

```bash
brew install tesseract tesseract-lang   # strongly recommended for scanned PDFs
```

HUGINN picks up to **six** installed Tesseract packs, preferring `deu` + `eng`, then
other Latin/European packs, then `ara` / CJK / Indic when present. Check what you have:

```bash
tesseract --list-langs
```

Useful extras (Debian/Ubuntu package names vary; Homebrew meta-package
`tesseract-lang` installs most of these):

| UI / docs | Tesseract code |
|-----------|----------------|
| German / English | `deu`, `eng` |
| French / Dutch / Spanish / Italian / Portuguese | `fra`, `nld`, `spa`, `ita`, `por` |
| Polish / Russian / Ukrainian / Czech / Hungarian / Romanian | `pol`, `rus`, `ukr`, `ces`, `hun`, `ron` |
| Danish / Swedish / Turkish / Greek | `dan`, `swe`, `tur`, `ell` |
| Arabic / Chinese / Japanese / Korean / Hindi / Nepali | `ara`, `chi_sim`, `jpn`, `kor`, `hin`, `nep` |

Mixing many scripts in one OCR pass can slow Tesseract and add noise — install only
the packs you need. For Arabic- or CJK-heavy folders, keep `deu+eng` plus that script.

Optional LLM OCR polish (fixes `fiir`→`für`, truncated words, etc.):

```yaml
huginn:
  correct_ocr: true
```

When enabled, HUGINN runs Tesseract/vision OCR first, then asks the local LLM to correct the text before classification. Digital `pdftotext` results are left unchanged.

After upgrading enrich heuristics, re-apply them without an LLM pass:

```bash
curl -X POST http://127.0.0.1:8787/api/huginn/reenrich
python3 scripts/huginn-quality.py   # optional: bench accuracy vs filename hints
```

### Other clients later

Kronk already uses the OpenAI chat API. Further providers (cloud APIs, LM Studio, …) only need a new adapter; Heimdall stays unchanged.

## Supported documents (VAKT)

Watched/versioned today:

- PDF, images (PNG/JPEG/TIFF/…)
- Microsoft Office: Word, Excel, **PowerPoint** (incl. macro/template variants)
- OpenDocument / LibreOffice / OpenOffice: `odt`, `ods`, `odp`, `odg`, …
- Apple iWork: **Pages**, **Numbers**, **Keynote** (`.key`)
- Text / mail: `txt`, `md`, `csv`, `rtf`, `eml`

Analysis / search text today:

- Images (OCR / vision), PDFs (Poppler + Tesseract / vision), plain text, parsed `.eml`
- **Office**: DOCX family, XLSX, PPTX, OpenDocument (ODT/ODS/ODP + flat FOD*), RTF
- **iWork** (Pages/Numbers/Keynote): Preview.pdf, or export via Pages/Numbers/Keynote on macOS, or OCR of `preview.jpg` (Tesseract)
- **Legacy** `.doc` / `.xls` / `.ppt`: optional system tools (`antiword`, `catdoc`, `xls2csv`, `catppt`) or LibreOffice (`soffice`)

## API

- `GET /api/health` — includes `huginn.active`, `pending`, `done`, `total` for the analysis progress bar
- `GET /api/docs` — list embedded user guides
- `GET /api/docs/{lang}` — guide markdown (`en` / `de`)
- `GET /api/documents?archived=0|1|all` — default active only; `1` = archive; `all` = both
- `GET /api/search?q=…&path_prefix=…` — MUNINN FTS5 + SKALD hits when no `path_prefix` (AND; wildcards; `type:` / `tag:` / `path:` / `archived:yes|all`; folder scope)
- `GET /api/search/stream?q=…&path_prefix=…` — NDJSON stream of the same search (partial chunks, then `phase=done`); SKALD hits have `source:"skald"` + `entity` / `entity_id`
- `GET /api/documents/{id}`
- `GET /api/documents/{id}/versions`
- `GET /api/documents/{id}/versions/{n}/file` — immutable snapshot
- `POST /api/documents/{id}/versions/{n}/launch` — open snapshot copy in host app
- `POST /api/documents/{id}/versions/{n}/restore` — write snapshot back to working path
- `GET /api/documents/{id}/file`
- `POST /api/documents/{id}/launch` — open working file with host default app (Word, Preview, Excel, …)
- `POST /api/documents/{id}/reveal` — select working file in Finder / Explorer / file manager (host desktop)
- `POST /api/documents/{id}/analyze` — optional `?enrich=1` for heuristics only
- `POST /api/documents/{id}/archive` — soft-flag + move under `muninn.archive_dir` (default `Archiv/`)
- `POST /api/documents/{id}/unarchive` — restore path and clear archive flag
- `GET /api/muninn/archive-rules/preview` — dry-run age/type rules from config
- `POST /api/muninn/archive-rules/apply` — archive all rule matches
- `GET /api/settings/archive` — effective archive admin settings
- `PUT /api/settings/archive` — save rules/auto-archive to `.heimdall/archive_settings.json`
- `GET /api/settings/smtp` — global SMTP settings (password omitted)
- `PUT /api/settings/smtp` — save SMTP to `.heimdall/smtp_settings.json`
- `GET /api/post/settings` — IMAP ingest settings (passwords omitted)
- `PUT /api/post/settings` — save IMAP settings to `.heimdall/imap_settings.json`
- `GET /api/post/status` — mailbox fetch status
- `GET /api/post/journal` — journal of applied mail rules
- `POST /api/post/fetch` — fetch inbox mail now
- `POST /api/post/rules/apply` — apply mail rules to the current inbox
- `GET /api/post/receipts` — receipts waiting for confirmation
- `GET /api/post/receipts/{id}` — pending receipt with mail text
- `GET /api/post/receipts/{id}/file/{index}` — pending receipt attachment preview
- `POST /api/post/receipts/{id}/confirm` — file a pending mail as a receipt and move it to IMAP folder Belege
- `POST /api/post/receipts/{id}/reject` — leave a pending mail in the inbox
- `POST /api/post/receipts/{id}/open` — open the pending mail in the default mail program
- `POST /api/post/journal/{id}/open` — open a journal mail in the default mail program
- `POST /api/huginn/reenrich` — re-apply enrich rules to all documents (no LLM)
- `DELETE /api/documents/{id}`

Document types (`doc_type`): `invoice`, `receipt`, `contract`, `letter`, `email`, `id`, `bank`, `recruiting`, `tax`, `other`. Details: [user guide](./docs/en/USER_GUIDE.md#5-document-types-doc_type).

## Layout on disk

```text
<data_or_nas>/
  your files…
  .heimdall/
    docs/<doc-id>.json
    versions/<doc-id>/<timestamp>-<hash>.ext
    muninn/index.db          # derived FTS5 search index (MUNINN)
    imap_settings.json       # IMAP mailboxes, folders, and mail rules
    smtp_settings.json       # outbound SMTP
    post/                    # pending receipts, journal, receipt training
```

Point `watch.paths` at an absolute NAS folder to share documents across machines. Sidecars and versions live on the share; each Heimdall instance can analyze locally.

## Build with Dagger

Install the [Dagger CLI](https://docs.dagger.io/install) (this repo targets **v0.21.10**).

```bash
# unit tests
dagger call test

# cross-build release binaries → ./dist
dagger call check --version=0.0.1 export --path=./dist

# list targets
dagger call targets
```

Makefile helpers:

```bash
make dagger-test
make dagger-check   # VERSION from internal/version/version.go
make build          # host binary → ./build/heimdall
make build-all      # common GOOS/GOARCH via Go directly
```

Release artifacts are named like `heimdall_darwin_arm64`, `heimdall_linux_amd64`, `heimdall_windows_amd64.exe`, …

### Platforms

| OS | Architectures |
|----|----------------|
| macOS (`darwin`) | `amd64`, `arm64` |
| Linux | `amd64`, `arm64`, `386`, `armv7` |
| Windows | `amd64`, `arm64`, `386` |

## GitHub Actions / releases

Workflow: `.github/workflows/ci.yml`

- **Push / PR**: `dagger call test`
- **Tag `v*`** (e.g. `v0.0.1`): test + cross-build, then GitHub Release with `dist/*` and notes from `CHANGELOG.md`

```bash
# after updating CHANGELOG.md + internal/version/version.go
git tag v0.5.2
git push origin v0.5.2
```

## Config

See `config.example.yaml` (native) and `config.docker.yaml` (containers).

## Changelog

See [CHANGELOG.md](./CHANGELOG.md).
