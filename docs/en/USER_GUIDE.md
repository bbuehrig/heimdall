# Heimdall user guide

**DOCUMENT INTELLIGENCE** — find, open, and understand your documents. Files stay on your disk or NAS; Heimdall watches folders, versions them, and analyzes them with a local AI (Ollama).

Open this guide anytime with **Help** in the header (switch **DE** / **EN** in the drawer).

German handbook: [`../de/BENUTZERHANDBUCH.md`](../de/BENUTZERHANDBUCH.md).

---

## 1. What you can do

- Browse documents as a **timeline** or by **folder** (as on disk)
- **Search** titles, tags, paths, and full text
- **Archive** documents you are done with (file moves under `Archiv/`, hidden from Activity)
- Create **outbound invoices** (SKALD: PDF/A ZUGFeRD + XRechnung XML)
- **Open** a file in your usual app (Word, Preview, Excel, …)
- **Reveal** it in Finder / Explorer
- See **AI results**: type, title, tags, extracted fields, OCR text
- Track **versions** when a file changes; restore an older snapshot if needed
- Watch **analysis progress** while new files are classified

You do not upload files to a cloud: Heimdall works on folders you already use.

---

## 2. First steps

1. Start Heimdall (see [Install and configuration](#8-install-and-configuration) if needed).
2. Open [http://127.0.0.1:8787](http://127.0.0.1:8787) in your browser.
3. Choose your **language** in the header (saved for next time).
4. Put documents into the watched folder (often `./data`, or the path set in config).
5. Wait for the progress bar (**completed / total**) if many files are analyzed.
6. Heimdall opens in **Folders** by default. Switch to **Activity** for the newest files, or type in the **search** field.

Your last view, folder path, folder layout (Contents/Columns), and search are **remembered** in the browser — after a reload or Heimdall restart you continue where you left off.

Status text next to the buttons shows that Heimdall is online and which AI models are configured.

![Activity view with newest documents](../images/01-activity.png)

---

## 3. Views

### Folders (default)

Browse one folder at a time, with breadcrumbs and parent (`..`) like a file manager. This is the starting view for new sessions. **Archived documents are not listed here** — use the Archive view.

### Activity

Newest documents first. Good for “what just arrived?” and for catching up after a batch of new files. Archived documents are hidden here.

### Archive

Shelved documents. Use **Archive** in the document drawer to move a file under `Archiv/` (config: `muninn.archive_dir`) and remove it from Activity. **Restore from archive** moves it back. Search from this view includes `archived:yes` automatically.

**Rules (age + type):** in config under `muninn.archive_rules` (types + `older_than` like `365d` / `10y`, optional `auto_archive`). Age uses the extracted document date when present, otherwise the ingest date. Archive folder and auto-apply also via **Settings**.

![Archive view](../images/06-archive.png)

### Invoices (SKALD)

Outbound invoices: set **Seller and layout** under **Settings → Invoicing**, then manage **Customers**/**Articles** in the Invoices view. Drafts open in a **full-screen editor** with **PDF preview** (ENTWURF watermark). **Approve** allocates the number and writes a **PDF/A with ZUGFeRD** plus **XRechnung XML** under `Ausgangsrechnungen/`. Download always; e-mail only with `skald.smtp`. Approved invoices are immutable — use a **credit note** for corrections.

### Folder layout

- **Contents** — list of the current folder only  
- **Columns** — path as Miller columns (context without a full tree)

![Folders view](../images/02-folders.png)

Search can be limited to the current folder (see [Search](#5-search)).

### Header actions

| Control | What it does |
|---------|----------------|
| Language | UI language |
| Progress bar | Analysis **done / total** while HUGINN works |
| Status | Online / version / model |
| **Settings** | Archive rules, auto-archive, archive folder |
| **Help** | This handbook |
| **Refresh** | Reload the document list |

![Settings drawer for archive rules](../images/07-settings.png)

![Help drawer with the user guide](../images/04-help.png)

---

## 4. Working with a document

Each row shows a title (or file name), type badge, path, and date.

| Action | How |
|--------|-----|
| Open file | Click the row, or **Open with app** in the info drawer |
| Reveal on disk | File-manager icon / **Reveal** in the drawer |
| Details | Info icon → side drawer |
| Download | From the drawer (HTTP download of the working file) |
| Archive / Restore | **Archive** or **Restore from archive** in the drawer |
| Re-analyze | **Re-analyze** in the drawer (runs AI again) |
| Delete | **Delete** in the drawer (file + metadata + versions — confirmed) |

### Info drawer

Typical contents:

- Type, tags, summary  
- Extracted fields (vendor, amount, date, IBAN, … when found)  
- Full text / OCR  
- **Versions**: open a snapshot, open a copy in an app, or **restore** it as the current file  

![Document info drawer](../images/05-document.png)

Historical versions open as a copy so saving there does not overwrite the original until you restore.

### Badges

Badges show the type **in the UI language** (e.g. “Tax”, “Invoice”). Hover shows the English key (`tax`, `invoice`, …).

| Badge | Meaning |
|-------|---------|
| pending | Still waiting for analysis |
| Invoice, Receipt, Bank, Tax, … | Document type from analysis |
| unknown | No type yet (e.g. skipped asset) |

The info drawer shows the localized label and the English key in parentheses.

---

## 5. Search

The search field is always in the header.

- Words are combined with **AND** (all must match).
- Wildcards: `Mega*` (prefix), `*invoice`, `a?cme`.
- Filters (examples):
  - `type:tax` — document type (**values are always English**: `tax`, `invoice`, … — not localized)  
  - `tag:steuer` — tag (free-form; often in the document language)  
  - `path:rechnungen` — path fragment  
  - `archived:yes` — only archived documents (`archived:all` = both)  
- Below the search field: **type chips** (localized labels). Click toggles `type:…` using the English key.
- Umlauts are folded (`ä` ↔ `ae`).

### Folder scope

In **Folders** view you can search **only under the current folder**, or switch to **Everywhere**. The scope button next to the search field shows which mode is active.

![Search results for type:tax / type:invoice](../images/03-search.png)

Results open the same way as in Activity: click to open, info for details.

---

## 6. Document types

Analysis stores one **English** type (`tax`, `invoice`, …). The UI shows a localized label; search and chips still use the English keys. Titles and tags are often in the document language.

| Type | Typical documents |
|------|-------------------|
| `invoice` | Invoice / Rechnung (including accountant bills) |
| `receipt` | Receipt / Quittung / Beleg |
| `contract` | Contract, lease, insurance policy / application |
| `letter` | Letter, reminder, cancellation, power of attorney |
| `email` | E-mail |
| `id` | ID / passport |
| `bank` | Bank statement / Kontoauszug |
| `recruiting` | CV, cover sheet, application pack |
| `tax` | Tax notice, return, Finanzamt mail (not advisor tip sheets) |
| `other` | Offer, note, tip newsletter, SEPA mandate, trade registration, … |

If a type looks wrong, open the document and use **Re-analyze**, or ask an admin to refresh enrich rules after a Heimdall update.

---

## 7. Everyday tips

- Drop files into the watched tree; Heimdall notices new and changed files automatically.
- Prefer clear file names (e.g. `2024-03-Rechnung-Acme.pdf`) — they help classification and search.
- While many files analyze, leave the UI open: the progress bar and list update on their own.
- Use `type:` and `tag:` filters to build a working set (e.g. `type:tax` for tax notices).
- Restore a version only when you intend to replace the current working file.
- **Help** always shows the handbook that ships with your installed version.

---

## 8. Install and configuration

Short overview for getting Heimdall running. Full detail: root [`README.md`](../../README.md).

### Start (native)

```bash
cp config.example.yaml config.yaml
# set watch.paths / huginn if needed
go run ./cmd/heimdall -config config.yaml
# or: make build && ./build/heimdall -config config.yaml
```

### Start (Docker)

```bash
mkdir -p data
docker compose up --build
```

### Useful settings

| Setting | Purpose |
|---------|---------|
| `watch.paths` | Folders to watch (empty = `data_dir`) |
| `http.addr` | UI address (default `127.0.0.1:8787`) |
| `huginn.enabled` | Turn AI analysis on/off |
| `huginn.provider` | `kronk` (default in example) or `ollama` |
| `huginn.text_model` / `vision_model` | Kronk GGUF ids or Ollama tags |
| `watch.ignore_patterns` | Skip noise (e.g. `**/website/**`) |
| `muninn.archive_dir` / `archive_rules` | Archive folder and age/type rules (Settings UI overrides YAML) |

For analysis you typically need **Kronk** (`kronk server start`, port 11435) or **Ollama**, plus optional **Poppler** / **Tesseract** for PDFs and scans. With Ollama, verify models via `./scripts/verify-ollama.sh`.

Documents and versions live next to your files under `.heimdall/` — safe to back up with the rest of the folder.
