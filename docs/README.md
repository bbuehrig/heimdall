# Heimdall documentation

**User handbooks** (English + German) focused on using the app. Install/config is one chapter; deep operator detail stays in the root [README](../README.md).

Keep guides in sync with behaviour changes; also update [`CHANGELOG.md`](../CHANGELOG.md) and [`README.md`](../README.md).

| Language | Guide |
|----------|--------|
| English | [User guide](./en/USER_GUIDE.md) |
| Deutsch | [Benutzerhandbuch](./de/BENUTZERHANDBUCH.md) |
| In the app | Header **Help** / **Hilfe** → embedded guides (`GET /api/docs/{lang}`) |
| Screenshots | [`docs/images/`](./images/) (`01`–`07`, also at `/docs/images/…`) — **fake demo data only**, never real customer files. Includes Archive + Settings. Regenerate via `scripts/seed-docs-demo-data.py` + `scripts/capture-docs-screenshots.py` against a demo instance on `:8788`. |
