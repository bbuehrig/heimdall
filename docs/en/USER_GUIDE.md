# Heimdall User Guide

**DOCUMENT INTELLIGENCE** — find, open, and understand documents. Files stay on disk or NAS; Heimdall watches folders, versions them, and analyzes them with local AI. Create outbound invoices with **SKALD**.

Open this guide via **Help** in the header (**DE** / **EN**). Help jumps to the section for the current view.

Deutsch: [`../de/BENUTZERHANDBUCH.md`](../de/BENUTZERHANDBUCH.md).

---

## 1. Overview and navigation {#help-overview}

Heimdall is local-first: no cloud required. Bottom right, the **status bar** shows online state, version, and AI model.

### Left navigation

| Item | Content |
|------|---------|
| **Folders** | Files: **Contents** / **Columns** / **Latest** (default: Contents) |
| **Archive** | Shelved documents |
| **Mail** | Receipt list and journal of mail rules |
| **Invoices** | SKALD — outbound invoices, time, projects, customers, items |

Header and left menu stay fixed; only the main pane scrolls.

### Header

| Element | Function |
|---------|----------|
| Type filters | Above the search field — set `type:invoice` etc. |
| Search | Always visible; scope Everywhere or current folder |
| Progress | Analysis done / total (HUGINN) |
| **Settings** | Language, Archive, E-mail, Invoicing |
| **Help** | This handbook (contextual) |

![Folders — Contents](../images/02-folders.png)

![Help](../images/04-help.png)

### First steps

1. Start Heimdall (see [Install](#7-install-and-configuration)).
2. Browser: [http://127.0.0.1:8787](http://127.0.0.1:8787).
3. Choose the language under **Settings**.
4. Put files in the watched folder (often `./data`).
5. Wait for the analysis progress bar if many files are new.
6. Browse under **Folders**, or use **Latest** for newly arrived files.
7. Optional: add IMAP mailboxes under **Settings → E-mail**.

The browser remembers view, folder path, and search.

---

## 2. Folders {#help-folders}

Under **Folders** you work with **files only** (not invoice master data). Three layouts in the folder chrome:

| Mode | Meaning |
|------|---------|
| **Contents** (default) | One folder at a time, breadcrumbs and `..` like a file manager |
| **Columns** | Miller columns along the path — context without a full tree |
| **Latest** | Chronological list of active documents — “what just arrived?” |

### Latest files {#help-activity}

**Latest** mode: files only, newest first — no invoice workflow.

**Archived** files are hidden in all modes (use **Archive**).

![Folders — Contents](../images/02-folders.png)

![Folders — Columns](../images/14-folders-columns.png)

![Folders — Latest](../images/01-activity.png)

### Open files and details

| Action | Where |
|--------|--------|
| Open | Row or “Open with app” |
| Reveal in Finder/Explorer | Icon on the right |
| Details / versions | Info icon |
| Archive / Delete / Re-analyze | Drawer |

![Document info](../images/05-document.png)

### What happens in the background (VAKT · HUGINN · MUNINN)

When you drop a file into the watched folder:

1. **VAKT** detects it (filesystem events + poll), writes a sidecar under `.heimdall/docs/`, and stores immutable snapshots under `.heimdall/versions/` (content hash).
2. **HUGINN** analyzes:
   - Digital PDFs: text via Poppler (`pdftotext`)
   - Scans / images: OCR with Tesseract, optional vision LLM
   - `.eml`: sender, subject, date, mail text, and attachment names
   - Invoices and receipts: vendor from the letterhead, invoice or receipt number, and date; titles such as `Rechnung HAFVEN-28751 – Hafven GmbH & Co. KG`
   - Then classification, title, tags, and summary via the text model (**Kronk** or **Ollama**)
3. Plain text is stored once on the sidecar and reused for index and classification.
4. **MUNINN** updates the full-text index (SQLite FTS5 under `.heimdall/muninn/`) so header search stays fast.

The header shows **analysis progress** (done / total). From the drawer you can **Re-analyze** if the title or type is wrong.

Operator detail (models, OCR languages, config): root [`README.md`](../../README.md).

---

## 3. Archive {#help-archive}

Shelved documents. **Archive** moves the file under `Archiv/` and hides it under Folders. **Restore** puts it back on the old path. Versions stay under `.heimdall/versions/`.

Rules (age + type) under **Settings → Archive** or in config (`muninn.archive_rules`). Optional automatic apply on an interval.

![Archive view](../images/06-archive.png)

---

## 4. Invoices (SKALD) {#help-skald}

Under **Invoices** you get the sub-bar — **only** on this main item:

**Invoices · Time · Projects · Customers · Items**

SKALD is the composing counterpart to inbound analysis: you **create** outbound invoices (PDF/A ZUGFeRD + XRechnung XML). Approved files land in the output folder (default `Ausgangsrechnungen/`) so **VAKT** versions them like any other document.

### 4.1 How the pieces fit together

```text
Customer
  └── Project  (customer + allowed items/services + optional hour budget)
        ├── Tasks / time  (service + title, timer → billable time entries)
        └── Invoice       (customer, optional project, lines from items or time)
Items
  └── Products (each) and services (usually hours) with price & tax
```

| Piece | Role |
|-------|------|
| **Customer** | Bill-to party (address, VAT ID, optional payment terms) |
| **Items** | Line templates: product or service with SKU, price, tax rate |
| **Project** | Work package for a customer; allowed services; optional budget and payment terms |
| **Task / time** | Work on a project; timer; **Done** → time entry (15-minute rounding) |
| **Invoice** | Document to the customer; immutable after approve (PDF/A + XML) |

Settings: seller, layout, number series, output folder under **Settings → Invoicing**.

### 4.2 Invoice lifecycle

```text
Draft  →  Approve  →  (optional paid / partial payment)
              │
              ├─→ Send e-mail   (optional, after review)
              └─→ Cancel        (original cancelled, storno `{Number}-S`)
                                    └─→ Replacement invoice `{Number}-2`
```

| Status | Meaning |
|--------|---------|
| Draft | Editable; PDF preview with watermark |
| Approved | Number allocated; PDF/A + XML written; **immutable** |
| Sent | After a successful e-mail |
| Paid | Via “Record payment” (partial amounts allowed) |
| Cancelled | Via **Create storno**; storno `{Number}-S` is created |

### 4.3 Icons in lists — overview

Lists (invoices, customers, projects, items, time) use **the same icon buttons**. Hover for the full label; the status column also shows a short text.

**Status (invoice list, Status column)**

| Icon / short label | Meaning |
|--------------------|---------|
| Dashed circle · **Draft** | Draft — still editable |
| Document with check · **OK** | Approved |
| Paper plane · **Sent** | Sent |
| Circle with check · **Paid** | Paid |
| Circle with X · **Void** | Cancelled / storno |
| Warning triangle · **Due** | Overdue (below status when past due date) |

**Actions (right column in lists)**

| Icon | Meaning |
|------|---------|
| Pencil | **Edit** (draft / master data / time entry) |
| Arrow out of box | **Open** (approved invoice) |
| Invoice sheet | **Create invoice** (from project) |
| Play / Pause / Check | Timer: **Start** / **Stop** / **Done** (tasks) |

**Delete** is not in the lists — only in the edit screen (red Delete button).

The invoice list can be filtered: **All · Draft · Open · Overdue · Paid · Cancelled**. The **Due** column shows the date plus days remaining or overdue. Overdue is computed when the list opens: approved or sent invoices with an open amount whose **Due** date is before today. Drafts, paid, and cancelled invoices are not marked overdue. If an older approved invoice has no due date, the issue date is used (same as the PDF). If invoices are overdue, a work bar shows count and open amount; Open/Overdue sort by due date. After a dunning letter is issued, the last stage appears under the due date.

**Due** comes from **payment terms** (days): invoice date plus payment terms. Typical values are 7, 14 or 30 days; any other day count is allowed. You can change the terms on a draft. They can also sit on the customer or project; the project wins. If neither is set, the default is **7 days**.

![Invoice list](../images/08-skald-invoices.png)

### 4.4 Customers, items, projects

Tab **Customers** → **New customer**. Required: name and a sensible address/email for XRechnung. Payment terms are optional (empty = 7 days). For mailing, optional: **Invoice e-mail recipient**, **Invoice e-mail subject**, and **Invoice e-mail text**. Variables are listed under [4.8 Invoice e-mail](#48-invoice-e-mail).

![Customers](../images/11-skald-customers.png)

Tab **Items**: service (often hour `HUR`) or product. Empty SKU → next number from the series (`DL-…` / `ART-…`).

![Items](../images/12-skald-articles.png)

Tab **Projects**: name, customer, at least one service, optional hour budget and payment terms. You can start an invoice from a project.

![Projects](../images/10-skald-projects.png)

### 4.5 Time tracking

Tab **Time**.

1. **New task** — project, service, title.
2. **Start** / **Stop** — timer in segments (icon buttons).
3. **Done** — time entry with 15-minute rounding and the service rate.

**Time entries**: filter Open / Billed / All; grouped by customer. Select open entries → **Create invoice from selection**. Edit via pencil icon; delete only in the edit screen.

![Time](../images/09-skald-time.png)

### 4.6 Create an invoice

**Option A — manual**

1. Tab **Invoices** → **New invoice**.
2. Customer (or via project), optional project.
3. Add lines (often from items).
4. Check or change **payment terms** — they set the **Due** date.
5. Optionally tick **Send by e-mail**.
6. Save, check preview.
7. **Approve** — PDF/A ZUGFeRD + XRechnung XML in the output folder. If **Send by e-mail** is set, the compose dialog opens for review.

**Option B — from time:** select open entries → create invoice → approve.

**Option C — from project:** invoice-sheet icon on the project → customer/project prefilled.

![Invoice editor](../images/13-skald-invoice-editor.png)

### 4.7 After approve

Actions are grouped: **Document**, **Send**, **Payment**, **Dunning**, **Correction**. The frozen PDF stays visible under the invoice details; there is no **Preview PDF** button after approve. Download issued dunning letters from the **Dunning** list under the invoice details.

| Action | Meaning |
|--------|---------|
| Reveal in Finder/Explorer | PDF on disk |
| Download PDF/A | Download |
| Send e-mail | Only if set on the draft: dialog with recipient, subject, text, and attachments. See [4.8](#48-invoice-e-mail) |
| Record payment | Amount; partial OK |
| Payment reminder / 1st reminder / 2nd reminder | Only for an overdue invoice with an open amount, in that order. Own PDF in the output folder. New deadline: 7 days. The invoice PDF stays unchanged. Nothing is sent automatically. |
| Create storno | Storno `{Number}-S`. See [4.9](#49-cancelling) |
| Replacement invoice | Only for a cancelled invoice. See [4.10](#410-replacement-invoice) |

Corrections go through **Create storno**. The approved invoice stays unchanged. After storno you can create a replacement invoice.

### 4.8 Invoice e-mail

SMTP lives under **Settings → E-mail**: host, port, user, password, from address, and optional from name. The from address must be an e-mail address. Without SMTP you can still download PDF/A and XML.

On the customer you can store:

- **Invoice e-mail recipient** — otherwise contact or customer e-mail is used
- **Invoice e-mail subject** and **Invoice e-mail text**

Empty subject or text uses `Rechnung {{invoice_number}}` or the default body with issue date, due date, and amount. Variables:

`{{customer_name}}`, `{{invoice_number}}`, `{{issue_date}}`, `{{due_date}}`, `{{period}}`, `{{period_start}}`, `{{period_end}}`, `{{gross}}`, `{{net}}`, `{{currency}}`, `{{subject}}`, `{{seller_name}}`

`{{period}}` becomes e.g. `Oktober 2026` when start and end fall in the same month.

On the draft, tick **Send by e-mail**. After **Approve**, **Send invoice** opens with recipient, subject, text, and PDF/A plus XRechnung XML. You can still edit recipient, subject, and text. **Send** mails the invoice and sets the status to **sent**. **Cancel** closes the dialog; the approved invoice stays. Later, **Send e-mail** in the **Send** group opens the same dialog again. Drafts and cancelled invoices cannot be mailed.

### 4.9 Cancelling

Approved, sent, or paid invoices are cancelled under **Correction** with **Create storno**. Heimdall asks for confirmation, then creates storno `{Number}-S` with negative quantities. The original becomes **cancelled** and keeps its PDF/A and XML. Related time entries become open again. Delete drafts instead; a storno invoice itself cannot be cancelled. The action cannot be undone.

Cancelled invoices appear under the **Cancelled** filter.

### 4.10 Replacement invoice

After storno, the cancelled original shows **Replacement invoice** under **Correction**. It opens a draft when none is already open:

- Lines, time entries, subject, service period, and payment terms come from the original
- Issue date is today; note `Ersatz zu {Number}`
- **Send by e-mail** is off; you can edit the draft

**Approve** assigns `{Number}-2`, then the next free suffix (`-3`, …). The regular number series stays untouched. If an open replacement draft or a still-active replacement exists, the button opens that invoice. After storno of the replacement, the next suffix is used. A storno invoice itself has no replacement invoice.

---

## 5. Mail (IMAP) {#help-post}

Under **Mail**, Heimdall fetches the inboxes of the configured IMAP mailboxes. Settings live under **Settings → E-mail**.

Heimdall reads the inbox. Mail rules run first, then receipt detection. Under **Mail → Receipts** only mails appear that the AI recognizes as a receipt or invoice. Signature images, profiles, contracts, and intermediary mail stay out of that list and in the inbox unless a rule applies. The AI reads sender, subject, mail text, and PDF text. The green check and red cross train later recognition.

Under **Mail → Receipts** you go through the candidates. You see the mail text (including HTML) and a PDF or image preview. The green check saves the files under `Mail/Belege/<year>/<month>/`, moves the mail to the IMAP folder **Belege**, and writes the action to the journal. The red cross leaves the mail in the inbox.

![Mail — Receipts](../images/15-post-receipts.png)

The **journal** shows executed mail rules and confirmed receipts. Date, Mail, Rule/Result, and NAS sit side by side; Mail is the wide column. Rules run on fetch and through **Apply rules**, without calling the AI. A filing rule saves the mail on the NAS, sets a green flag in the inbox, and leaves the mail there. Apple Mail shows the green flag; a smart mailbox can filter on **Flag is green**. A delete rule moves the mail to the server IMAP trash / bin. A click on the subject opens the mail in the default mail program through the Message-ID.

![Mail — Journal](../images/16-post-journal.png)

Heimdall does not file intermediary mail on its own. Add a rule, for example by domain or subject `Projektanfrage`, with the action **File on NAS**.

Under **Settings → E-mail** you set the receipts folder, the IMAP folder **Belege**, the trash folder (empty or **Gelöscht** uses the server Trash/Bin), and the mail rules. A rule checks sender, domain, subject, and body. Save the settings after editing rules.

---

## 6. Search (header) {#help-search}

The search field lives in the **header**; **type filters** sit above it.

- Words = **AND**
- Wildcards: `Mega*`, `*invoice`, `a?cme`
- Filters: `type:tax` (English type keys!), `tag:…`, `path:…`, `archived:yes`
- With **Everywhere**, also SKALD: invoices, customers, projects, items, tasks, time — click opens the entry under Invoices
- Folder scope and `path:` / `archived:yes` keep search file-only

![Search](../images/03-search.png)

---

## 7. Settings {#help-settings}

| Area | Content |
|------|---------|
| Language | UI language (top of the drawer) |
| **Archive** | Auto-archive, interval, archive folder |
| **E-mail** | SMTP for sending; IMAP mailboxes, receipts folder, IMAP folder Belege, trash, mail rules |
| **Invoicing** | Seller, layout, numbers, folder & import |

Separate number series for invoices, articles, and services.

![Settings](../images/07-settings.png)

![Settings — Mailboxes](../images/18-settings-mailboxes.png)

![Settings — Mail rules](../images/17-settings-mail-rules.png)

---

## 8. Install and configuration

Short overview. Details: root [`README.md`](../../README.md).

```bash
cp config.example.yaml config.yaml
go run ./cmd/heimdall -config config.yaml
# or: make build && ./build/heimdall -config config.yaml
```

Docker: `docker compose up --build`.

Important keys: `watch.paths`, `http.addr`, `huginn.*`, `muninn.archive_*`, `smtp`, `skald.enabled` / `output_dir`.

Analysis typically needs **Kronk** or **Ollama**, optional Poppler/Tesseract. Data and versions live under `.heimdall/` next to your files.
