# Heimdall documentation

**User handbooks** (English + German) structured as: Overview → Folders (incl. AI/OCR) → Archive → Invoices (SKALD, incl. list icon legend, filters, due date / payment terms, e-mail compose, dunning, storno, replacement invoice, grouped editor actions) → Mail (IMAP ingest, AI receipts, rules, green flag, journal) → Search → Settings (incl. E-mail / IMAP) → Install. Operator detail stays in the root [README](../README.md).

Keep guides in sync with behaviour changes; also update [`CHANGELOG.md`](../CHANGELOG.md) and [`README.md`](../README.md).

| Language | Guide |
|----------|--------|
| English | [User guide](./en/USER_GUIDE.md) |
| Deutsch | [Benutzerhandbuch](./de/BENUTZERHANDBUCH.md) |
| In the app | Header **Help** / **Hilfe** → embedded guides (`GET /api/docs/{lang}`); jumps to the section for the current view |
| Screenshots | [`docs/images/`](./images/) (`01`–`18`) — **fake demo data only**. Folder modes, archive, search, Mail receipts/journal, settings/help (incl. IMAP mailboxes and mail rules), SKALD tabs + invoice editor. Regenerate: `scripts/seed-docs-demo-data.py` then `scripts/capture-docs-screenshots.py` against `:8788`. |
