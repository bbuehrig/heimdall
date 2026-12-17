# Heimdall brand

**DOCUMENT INTELLIGENCE**

## Palette

Markdown cannot draw colored boxes by itself — these are tiny SVG swatches so the colors show up in GitHub and most Markdown previews.

| | Token | Hex | Use |
|---|-------|-----|-----|
| ![Ink](swatch-ink.svg) | Ink | `#152018` | Wordmarks, structure |
| ![Forest](swatch-forest.svg) | Forest | `#1F6F5B` | Primary accent |
| ![Terracotta](swatch-terracotta.svg) | Terracotta | `#C46B2F` | Secondary accent / energy |
| ![Paper](swatch-paper.svg) | Paper | `#F3EFE6` | Background |

## Core

<p align="center">
  <img src="heimdall-logo.jpg" alt="Heimdall logo" width="320" />
</p>

<p align="center">
  <img src="heimdall-mark.jpg" alt="Heimdall mark" width="200" />
</p>

| File | Role |
|------|------|
| `heimdall-logo.jpg` | Core lockup (mark + name + claim) |
| `heimdall-mark.jpg` | Icon-only mark (app / favicon source) |

## Modules

Motifs follow Norse naming: guardian gate (Heimdall), sentinel eye (Vakt), ravens (Huginn/Muninn), bridge (Bifrost), skald/poet (Skald — composing outbound invoices).

### VAKT — watch · ingest · version

<p align="center">
  <img src="vakt-logo.jpg" alt="VAKT logo" width="260" />
</p>

### HUGINN — OCR · analyze · tag

<p align="center">
  <img src="huginn-logo.jpg" alt="HUGINN logo" width="260" />
</p>

### MUNINN — search · memory · archive

<p align="center">
  <img src="muninn-logo.jpg" alt="MUNINN logo" width="260" />
</p>

Active today for document search (SQLite FTS5) and archive (soft-flag + move under `Archiv/`).

### BIFROST — connect · export · DATEV

<p align="center">
  <img src="bifrost-logo.jpg" alt="BIFROST logo" width="260" />
</p>

### SKALD — outbound · invoice · e-bill

<p align="center">
  <img src="skald-logo.jpg" alt="SKALD logo" width="260" />
</p>

Outbound invoicing module (PDF/A ZUGFeRD + XRechnung XML), with GoBD-oriented immutable documentation after approve.

## Architecture diagram

<p align="center">
  <img src="architecture.svg" alt="Heimdall module architecture" width="720" />
</p>

Shows how VAKT, Heimdall core, HUGINN, MUNINN (FTS search + archive), and SKALD relate to the filesystem store; BIFROST remains planned (dashed). Used in the main [README](../README.md).

## Asset index

| File | Module |
|------|--------|
| `heimdall-logo.jpg` | Heimdall core lockup |
| `heimdall-mark.jpg` | Heimdall icon mark |
| `architecture.svg` | Module collaboration diagram |
| `vakt-logo.jpg` | VAKT |
| `huginn-logo.jpg` | HUGINN |
| `muninn-logo.jpg` | MUNINN |
| `bifrost-logo.jpg` | BIFROST |
| `skald-logo.jpg` | SKALD |
