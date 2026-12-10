## Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).
Current version: see `internal/version/version.go`.

### 0.1.0 – Initial Heimdall core

- **Brand**
  - Logo set in `brand/` for Heimdall, VAKT, HUGINN, MUNINN, and BIFROST.
- **Heimdall core**
  - Local-first document intelligence service with embedded web UI.
  - Claim: **LOCAL DOCUMENT INTELLIGENCE**.
  - HTTP API for health, documents, versions, and on-demand analysis.
  - Version flag (`-version`) and version field on `/api/health`.
- **VAKT**
  - Directory watching via fsnotify + polling (NAS-friendly).
  - Automatic ingest and content-hash versioning under `.heimdall/`.
  - Supported types: PDF/images, Microsoft Office (incl. PowerPoint),
    OpenDocument/LibreOffice, Apple iWork (Pages, Numbers, Keynote), text/mail.
- **HUGINN**
  - Ollama provider adapter (OpenAI-compatible local HTTP API).
  - Vision OCR + classification for images; PDF via `pdftoppm` (Poppler);
    plain-text analysis for `.txt`/`.md`/`.csv`/`.eml`.
  - Office binaries are ingested/versioned; extraction conversion planned next.
- **Storage**
  - Filesystem as source of truth; sidecars in `.heimdall/docs/`;
    immutable snapshots in `.heimdall/versions/`.
- **Build & release**
  - Dagger module for tests and cross-builds (macOS, Linux, Windows).
  - GitHub Actions: CI tests on push/PR; tagged `v*` releases publish binaries.
  - Dockerfile + `docker compose` for container deployments.
  - Makefile for local and cross builds.
