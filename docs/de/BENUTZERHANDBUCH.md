# Heimdall Benutzerhandbuch

**DOCUMENT INTELLIGENCE** — Dokumente finden, öffnen und verstehen. Die Dateien bleiben auf Festplatte oder NAS; Heimdall überwacht Ordner, versioniert sie und analysiert sie mit lokaler KI (Ollama).

Dieses Handbuch öffnest du jederzeit über **Hilfe** in der Kopfzeile (Umschalter **DE** / **EN** im Drawer).

English guide: [`../en/USER_GUIDE.md`](../en/USER_GUIDE.md).

---

## 1. Was du tun kannst

- Dokumente als **Zeitleiste** oder nach **Ordner** (wie auf der Festplatte) durchsuchen
- In Titeln, Tags, Pfaden und Volltext **suchen**
- Dokumente **archivieren** (Datei nach `Archiv/`, aus der Aktivität ausgeblendet)
- **Ausgangsrechnungen** erstellen (SKALD: PDF/A ZUGFeRD + XRechnung-XML)
- Eine Datei in der gewohnten App **öffnen** (Word, Vorschau, Excel, …)
- Im Finder / Explorer **zeigen**
- **KI-Ergebnisse** sehen: Typ, Titel, Tags, extrahierte Felder, OCR-Text
- **Versionen** bei Änderungen nachverfolgen und bei Bedarf wiederherstellen
- Den **Analyse-Fortschritt** beobachten, während neue Dateien klassifiziert werden

Du lädst nichts in eine Cloud hoch: Heimdall arbeitet auf Ordnern, die du schon nutzt.

---

## 2. Erste Schritte

1. Heimdall starten (siehe [Installation und Konfiguration](#8-installation-und-konfiguration), falls nötig).
2. Im Browser [http://127.0.0.1:8787](http://127.0.0.1:8787) öffnen.
3. **Sprache** in der Kopfzeile wählen (wird gespeichert).
4. Dokumente in den überwachten Ordner legen (oft `./data` oder der Pfad in der Config).
5. Bei vielen Dateien den Fortschrittsbalken (**erledigt / gesamt**) abwarten.
6. Heimdall startet standardmäßig in **Ordner**. Für die neuesten Dateien auf **Aktivität** wechseln oder die **Suche** nutzen.

Deine letzte Ansicht, der Ordnerpfad, das Ordner-Layout (Inhalt/Spalten) und die Suche werden im Browser **gemerkt** — nach Reload oder Heimdall-Neustart machst du dort weiter, wo du aufgehört hast.

Der Statustext neben den Buttons zeigt, dass Heimdall online ist und welche KI-Modelle konfiguriert sind.

![Ansicht Aktivität mit neuesten Dokumenten](../images/01-activity.png)

---

## 3. Ansichten

### Ordner (Standard)

Ein Ordner zur Zeit, mit Breadcrumbs und übergeordnetem Ordner (`..`) wie im Dateimanager. Das ist die Startansicht für neue Sitzungen. **Archivierte Dokumente erscheinen hier nicht** — dafür die Ansicht Archiv.

### Aktivität

Neueste Dokumente zuerst. Gut für „Was ist gerade angekommen?“ und zum Nachziehen nach einem Stapel neuer Dateien. Archivierte Dokumente fehlen hier.

### Archiv

Abgelegte Dokumente. Im Info-Drawer **Archivieren**: Datei nach `Archiv/` (Config: `muninn.archive_dir`), weg aus der Aktivität. **Aus Archiv holen** stellt den alten Pfad wieder her. Suche aus dieser Ansicht ergänzt automatisch `archived:yes`.

**Regeln (Alter + Typ):** in der Config unter `muninn.archive_rules` (Typen + `older_than` wie `365d` / `10y`, optional `auto_archive`). Alter = extrahiertes Dokumentdatum, sonst Anlagedatum. Archiv-Ordner und Auto-Anwenden auch über **Einstellungen**.

![Ansicht Archiv](../images/06-archive.png)

### Rechnungen (SKALD)

Ausgangsrechnungen: **Absender und Layout** unter **Einstellungen → Rechnungen**, dann **Kunden**/**Artikel** in der Ansicht Rechnungen. Entwürfe öffnen im **Vollbild-Editor** mit **PDF-Vorschau** (Wasserzeichen ENTWURF). **Freigeben** vergibt die Nummer und schreibt unter `Ausgangsrechnungen/` eine **PDF/A mit ZUGFeRD** plus **XRechnung-XML**. Download immer; E-Mail nur mit `skald.smtp`. Freigegebene Rechnungen sind unveränderlich — Korrekturen über **Gutschrift**.

### Ordner-Layout

- **Inhalt** — nur der aktuelle Ordner  
- **Spalten** — Pfad als Miller-Spalten (Kontext ohne ganzen Baum)

![Ansicht Ordner](../images/02-folders.png)

Die Suche kann auf den aktuellen Ordner begrenzt werden (siehe [Suche](#5-suche)).

### Kopfzeile

| Element | Funktion |
|---------|----------|
| Sprache | UI-Sprache |
| Fortschrittsbalken | Analyse **erledigt / gesamt**, während HUGINN arbeitet |
| Status | Online / Version / Modell |
| **Einstellungen** | Archiv-Regeln, Auto-Archiv, Archiv-Ordner |
| **Hilfe** | Dieses Handbuch |
| **Aktualisieren** | Dokumentliste neu laden |

![Einstellungen für Archiv-Regeln](../images/07-settings.png)

![Hilfe-Drawer mit Benutzerhandbuch](../images/04-help.png)

---

## 4. Mit einem Dokument arbeiten

Jede Zeile zeigt Titel (oder Dateiname), Typ-Badge, Pfad und Datum.

| Aktion | So geht’s |
|--------|-----------|
| Datei öffnen | Zeile anklicken oder **Mit App öffnen** im Info-Drawer |
| Auf der Festplatte zeigen | Dateimanager-Icon / **Im Dateimanager zeigen** |
| Details | Info-Icon → Seiten-Drawer |
| Download | Im Drawer (Arbeitsdatei per HTTP) |
| Archivieren / Aus Archiv holen | **Archivieren** bzw. **Aus Archiv holen** im Drawer |
| Erneut analysieren | **Erneut analysieren** im Drawer |
| Löschen | **Löschen** im Drawer (Datei + Metadaten + Versionen — mit Bestätigung) |

### Info-Drawer

Typische Inhalte:

- Typ, Tags, Zusammenfassung  
- Extrahierte Felder (Lieferant, Betrag, Datum, IBAN, … wenn erkannt)  
- Volltext / OCR  
- **Versionen**: Snapshot öffnen, Kopie in einer App öffnen oder als aktuelle Datei **wiederherstellen**  

![Dokument-Info-Drawer](../images/05-document.png)

Historische Versionen öffnen als Kopie — Speichern überschreibt das Original erst nach Wiederherstellen.

### Badges

Badges zeigen den Typ **in der UI-Sprache** (z. B. „Steuer“, „Rechnung“). Hover zeigt den englischen Schlüssel (`tax`, `invoice`, …).

| Badge | Bedeutung |
|-------|-----------|
| ausstehend / pending | Noch in der Analyse-Warteschlange |
| Rechnung, Beleg, Kontoauszug, Steuer, … | Dokumenttyp aus der Analyse |
| unbekannt | Noch kein Typ (z. B. übersprungenes Asset) |

Im Info-Drawer steht der lokalisierte Name und in Klammern der englische Schlüssel.

---

## 5. Suche

Das Suchfeld sitzt dauerhaft in der Kopfzeile.

- Wörter werden mit **UND** kombiniert (alle müssen passen).
- Wildcards: `Mega*` (Präfix), `*rechnung`, `a?cme`.
- Filter (Beispiele):
  - `type:tax` — Dokumenttyp (**Werte immer englisch**: `tax`, `invoice`, … — nicht `steuer`)  
  - `tag:steuer` — Tag (frei wählbar, oft in Dokumentsprache)  
  - `path:rechnungen` — Pfadfragment  
  - `archived:yes` — nur archivierte Dokumente (`archived:all` = beides)  
- Unter dem Suchfeld: **Typ-Chips** (lokalisiert beschriftet). Klick setzt/entfernt `type:…` mit dem englischen Schlüssel.
- Umlaute werden gefaltet (`ä` ↔ `ae`).

### Ordner-Scope

In der Ansicht **Ordner** kannst du nur **unter dem aktuellen Ordner** suchen oder auf **Überall** umschalten. Der Scope-Button neben der Suche zeigt den Modus.

![Suchergebnisse für type:tax / type:invoice](../images/03-search.png)

Treffer öffnest du wie in der Aktivität: Klick zum Öffnen, Info für Details.

---

## 6. Dokumenttypen

Die Analyse speichert einen **englischen** Typ (`tax`, `invoice`, …). Die UI zeigt ihn lokalisiert; Suche und Chips nutzen weiter die englischen Schlüssel. Titel und Tags sind oft in der Dokumentsprache.

| Typ | Typische Dokumente |
|-----|--------------------|
| `invoice` | Rechnung (auch Steuerberater-Rechnungen) |
| `receipt` | Quittung / Beleg |
| `contract` | Vertrag, Leasing, Versicherungspolice / -antrag |
| `letter` | Brief, Mahnung, Kündigung, Vollmacht |
| `email` | E-Mail |
| `id` | Ausweis / Reisepass |
| `bank` | Kontoauszug |
| `recruiting` | CV, Deckblatt, Bewerbungsunterlagen |
| `tax` | Steuerbescheid, Steuererklärung, Finanzamt (keine Tipps/Rundschreiben) |
| `other` | Angebot, Notiz, Tipps-Rundschreiben, SEPA-Mandat, Gewerbeanmeldung, … |

Wirkt ein Typ falsch: Dokument öffnen und **Erneut analysieren**, oder nach einem Heimdall-Update die Enrich-Regeln aktualisieren lassen.

---

## 7. Tipps für den Alltag

- Dateien in den überwachten Ordner legen; Heimdall erkennt Neu und Geändert automatisch.
- Aussagekräftige Dateinamen helfen (z. B. `2024-03-Rechnung-Acme.pdf`) — bei Klassifikation und Suche.
- Bei vielen Analysen die UI offen lassen: Fortschritt und Liste aktualisieren sich von selbst.
- Mit `type:` und `tag:` Arbeitsmengen bilden (z. B. `type:tax` für Steuerbescheide).
- Versionen nur wiederherstellen, wenn die aktuelle Arbeitsdatei ersetzt werden soll.
- **Hilfe** zeigt immer das Handbuch der installierten Version.

---

## 8. Installation und Konfiguration

Kurzüberblick zum Starten. Details: Root-[`README.md`](../../README.md).

### Start (nativ)

```bash
cp config.example.yaml config.yaml
# watch.paths / huginn bei Bedarf setzen
go run ./cmd/heimdall -config config.yaml
# oder: make build && ./build/heimdall -config config.yaml
```

### Start (Docker)

```bash
mkdir -p data
docker compose up --build
```

### Wichtige Einstellungen

| Einstellung | Zweck |
|-------------|--------|
| `watch.paths` | Überwachte Ordner (leer = `data_dir`) |
| `http.addr` | UI-Adresse (Standard `127.0.0.1:8787`) |
| `huginn.enabled` | KI-Analyse ein/aus |
| `huginn.provider` | `kronk` (Beispiel-Default) oder `ollama` |
| `huginn.text_model` / `vision_model` | Kronk-GGUF-IDs oder Ollama-Tags |
| `watch.ignore_patterns` | Rauschen auslassen (z. B. `**/website/**`) |
| `muninn.archive_dir` / `archive_rules` | Archiv-Ordner und Alters-/Typ-Regeln (UI-Einstellungen überschreiben die YAML) |

Für die Analyse brauchst du typischerweise **Kronk** (`kronk server start`, Port 11435) oder **Ollama**, optional **Poppler** / **Tesseract** für PDFs und Scans. Bei Ollama: `./scripts/verify-ollama.sh`.

Dokumente und Versionen liegen neben deinen Dateien unter `.heimdall/` — mit dem Ordner mit sichern.
