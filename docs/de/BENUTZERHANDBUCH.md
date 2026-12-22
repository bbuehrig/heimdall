# Heimdall Benutzerhandbuch

**DOCUMENT INTELLIGENCE** — Dokumente finden, öffnen und verstehen. Dateien bleiben auf Festplatte oder NAS; Heimdall überwacht Ordner, versioniert sie und analysiert sie mit lokaler KI. Ausgangsrechnungen erstellst du mit **SKALD**.

Dieses Handbuch öffnest du über **Hilfe** in der Kopfzeile (Umschalter **DE** / **EN**). Die Hilfe springt zur Stelle für die aktuelle Ansicht.

English: [`../en/USER_GUIDE.md`](../en/USER_GUIDE.md).

---

## 1. Überblick und Navigation {#help-overview}

Heimdall ist lokal: keine Cloud-Pflicht. Rechts unten zeigt die **Statuszeile** Online-Status, Version und KI-Modell.

### Linke Hauptnavigation

| Punkt | Inhalt |
|-------|--------|
| **Ordner** | Dateien: Modi **Inhalt** / **Spalten** / **Neueste** (Standard: Inhalt) |
| **Archiv** | Abgelegte Dokumente |
| **Post** | Belegliste und Journal der Mailregeln |
| **Rechnungen** | SKALD — Ausgangsrechnungen, Zeiten, Projekte, Kunden, Artikel |

Header und linkes Menü bleiben fest; nur der Hauptbereich scrollt.

### Kopfzeile

| Element | Funktion |
|---------|----------|
| Typ-Filter | Über dem Suchfeld — setzen `type:invoice` usw. |
| Suche | Dauerhaft; Scope „Überall“ oder aktueller Ordner |
| Fortschritt | Analyse erledigt / gesamt (HUGINN) |
| **Einstellungen** | Sprache, Archiv, E-Mail, Rechnungen |
| **Hilfe** | Dieses Handbuch (kontextbezogen) |

![Ordner — Inhalt](../images/02-folders.png)

![Hilfe](../images/04-help.png)

### Erste Schritte

1. Heimdall starten (siehe [Installation](#7-installation-und-konfiguration)).
2. Browser: [http://127.0.0.1:8787](http://127.0.0.1:8787).
3. Sprache unter **Einstellungen** wählen.
4. Dateien in den überwachten Ordner legen (oft `./data`).
5. Analyse-Fortschritt in der Kopfzeile abwarten, wenn viele Dateien neu sind.
6. Unter **Ordner** browseen oder **Neueste** für frisch angekommene Dateien.
7. Optional: IMAP-Postfächer unter **Einstellungen → E-Mail** eintragen.

Ansicht, Ordnerpfad und Suche merkt der Browser.

---

## 2. Ordner {#help-folders}

Unter **Ordner** arbeitest du nur mit **Dateien** (keine Rechnungs-Stammdaten). Drei Layouts in der Ordner-Leiste:

| Modus | Bedeutung |
|-------|-----------|
| **Inhalt** (Standard) | Ein Ordner zur Zeit, Breadcrumbs und `..` wie im Dateimanager |
| **Spalten** | Miller-Spalten entlang des Pfads — Kontext ohne kompletten Baum |
| **Neueste** | Chronologische Liste aktiver Dokumente — „Was ist gerade angekommen?“ |

### Neueste Dateien {#help-activity}

Modus **Neueste**: nur Dateien, neueste zuerst — kein Rechnungs-Workflow.

**Archivierte** Dateien fehlen in allen Modi (dafür **Archiv**).

![Ordner — Inhalt](../images/02-folders.png)

![Ordner — Spalten](../images/14-folders-columns.png)

![Ordner — Neueste](../images/01-activity.png)

### Dateien öffnen und Details

| Aktion | Wo |
|--------|-----|
| Öffnen | Zeile oder „Mit App öffnen“ |
| Im Finder/Explorer zeigen | Icon rechts |
| Details / Versionen | Info-Icon |
| Archivieren / Löschen / Erneut analysieren | Drawer |

![Dokument-Info](../images/05-document.png)

### Was im Hintergrund passiert (VAKT · HUGINN · MUNINN)

Wenn du eine Datei in den überwachten Ordner legst:

1. **VAKT** erkennt sie (Dateisystem-Events + Poll), legt eine Sidecar unter `.heimdall/docs/` an und speichert unveränderliche Snapshots unter `.heimdall/versions/` (Inhalts-Hash).
2. **HUGINN** analysiert:
   - Digitale PDFs: Text über Poppler (`pdftotext`)
   - Scans / Bilder: OCR mit Tesseract, optional Vision-LLM
   - `.eml`: Absender, Betreff, Datum, Mailtext und Anhangnamen
   - Rechnungen und Belege: Lieferant aus dem Briefkopf, Rechnungs- oder Belegnummer und Datum; Titel etwa `Rechnung HAFVEN-28751 – Hafven GmbH & Co. KG`
   - Danach Klassifikation, Titel, Tags und Zusammenfassung über das Textmodell (**Kronk** oder **Ollama**)
3. Der Klartext landet einmal auf der Sidecar und wird für Index und Klassifikation wiederverwendet.
4. **MUNINN** aktualisiert den Volltextindex (SQLite FTS5 unter `.heimdall/muninn/`), damit die Kopfzeilen-Suche schnell bleibt.

In der Kopfzeile siehst du den **Analyse-Fortschritt** (erledigt / gesamt). Über den Drawer kannst du **Erneut analysieren**, wenn Titel oder Typ nicht passen.

Operator-Details (Modelle, OCR-Sprachen, Config): Root-[`README.md`](../../README.md).

---

## 3. Archiv {#help-archive}

Abgelegte Dokumente. **Archivieren** verschiebt die Datei nach `Archiv/` und blendet sie unter Ordner aus. **Aus Archiv holen** stellt den alten Pfad wieder her. Versionen bleiben unter `.heimdall/versions/`.

Regeln (Alter + Typ) unter **Einstellungen → Archiv** oder in der Config (`muninn.archive_rules`). Optional automatisches Anwenden in Intervallen.

![Ansicht Archiv](../images/06-archive.png)

---

## 4. Rechnungen (SKALD) {#help-skald}

Unter **Rechnungen** erscheint die Unterleiste — **nur** in diesem Hauptpunkt:

**Rechnungen · Zeiten · Projekte · Kunden · Artikel/DL**

SKALD ist das Gegenstück zur eingehenden Analyse: du **erstellst** Ausgangsrechnungen (PDF/A ZUGFeRD + XRechnung-XML). Freigegebene Dateien landen im Ausgabeordner (Standard `Ausgangsrechnungen/`), damit **VAKT** sie wie jedes andere Dokument versioniert.

### 4.1 Zusammenhang der Bausteine

```text
Kunde
  └── Projekt  (Kunde + erlaubte Artikel/Leistungen + optional Stundenbudget)
        ├── Aufgaben / Zeiten  (Leistung + Titel, Timer → abgerechnete Zeiteinträge)
        └── Rechnung           (Kunde, optional Projekt, Positionen aus Artikeln oder Zeiten)
Artikel/DL
  └── Produkte (Stück) und Dienstleistungen (meist Stunden) mit Preis & Steuer
```

| Baustein | Rolle |
|----------|--------|
| **Kunde** | Rechnungsempfänger (Adresse, USt-IdNr., optionales Zahlungsziel) |
| **Artikel/DL** | Vorlagen für Positionen: Produkt oder Dienstleistung mit SKU, Preis, Steuersatz |
| **Projekt** | Arbeitspaket an einem Kunden; erlaubte Leistungen; optional Budget und Zahlungsziel |
| **Aufgabe / Zeit** | Tätigkeit am Projekt; Timer; **Fertig** → Zeiteintrag (15-Minuten-Rundung) |
| **Rechnung** | Dokument an den Kunden; nach Freigabe unveränderlich (PDF/A + XML) |

Einstellungen: Absender, Layout, Nummernkreise, Ausgabeordner unter **Einstellungen → Rechnungen**.

### 4.2 Lifecycle einer Rechnung

```text
Entwurf  →  Freigeben  →  (optional bezahlt / Teilzahlung)
                │
                ├─→ Per E-Mail   (optional, nach Prüfung senden)
                └─→ Stornieren   (Original storniert, Storno `{Nummer}-S`)
                                      └─→ Ersatzrechnung `{Nummer}-2`
```

| Status | Bedeutung |
|--------|-----------|
| Entwurf | Editierbar; PDF-Vorschau mit Wasserzeichen |
| Freigegeben | Nummer vergeben; PDF/A + XML geschrieben; **unveränderlich** |
| Versendet | Nach erfolgreichem Mailversand |
| Bezahlt | Über „Zahlung erfassen“ (auch Teilbeträge) |
| Storniert | Über **Stornieren**; dazu entsteht Storno `{Nummer}-S` |

### 4.3 Icons in Listen — Übersicht

Listen (Rechnungen, Kunden, Projekte, Artikel, Zeiten) nutzen **einheitliche Icon-Buttons**. Tooltip zeigt die volle Bezeichnung; in der Status-Spalte steht zusätzlich ein Kurzlabel.

**Status (Rechnungsliste, Spalte Status)**

| Icon / Kurzlabel | Bedeutung |
|------------------|-----------|
| gestrichelter Kreis · **Entwurf** | Entwurf — noch editierbar |
| Dokument mit Haken · **frei** | Freigegeben |
| Papierflieger · **vers.** | Versendet |
| Kreis mit Haken · **bezahlt** | Bezahlt |
| Kreis mit Kreuz · **storno** | Storniert / Storno |
| Warndreieck · **fällig** | Überfällig (unter dem Status, wenn Fälligkeit überschritten) |

**Aktionen (rechte Spalte in Listen)**

| Icon | Bedeutung |
|------|-----------|
| Stift | **Bearbeiten** (Entwurf / Stammdaten / Zeiteintrag) |
| Pfeil aus Kasten | **Öffnen** (freigegebene Rechnung) |
| Rechnungsblatt | **Rechnung erstellen** (vom Projekt) |
| Play / Pause / Haken | Timer: **Start** / **Stopp** / **Fertig** (Aufgaben) |

**Löschen** gibt es in den Listen nicht — nur in der jeweiligen Bearbeitungs-Maske (roter Löschen-Button).

Die Rechnungsliste lässt sich filtern: **Alle · Entwurf · Offen · überfällig · bezahlt · storniert**. Die Spalte **Fällig** zeigt Datum und Resttage bzw. Überfälligkeit. Überfällig wird beim Öffnen der Liste berechnet: freigegebene oder versendete Rechnungen mit offenem Betrag, deren **Fällig** vor dem heutigen Tag liegt. Entwürfe, bezahlte und stornierte Rechnungen zählen nicht. Fehlt bei einer älteren freigegebenen Rechnung das Fälligkeitsdatum, gilt das Rechnungsdatum (wie im PDF). Gibt es überfällige Rechnungen, erscheint eine Arbeitsleiste mit Anzahl und offenem Betrag; Filter Offen/überfällig sortieren nach Fälligkeitsdatum. Nach einem Mahnschreiben steht die zuletzt erstellte Stufe unter dem Fälligkeitsdatum.

**Fällig** ergibt sich aus **Zahlungsziel** (Tage): Rechnungsdatum plus Zahlungsziel. Üblich sind 7, 14 oder 30 Tage, jede andere Tageszahl ist möglich. Am Entwurf lässt sich das Zahlungsziel ändern. Optional steht es am Kunden oder am Projekt; das Projekt hat Vorrang. Fehlt beides, gelten **7 Tage**.

![Rechnungsliste](../images/08-skald-invoices.png)

### 4.4 Kunden, Artikel, Projekte

Tab **Kunden** → **Neuer Kunde**. Pflicht: Name und sinnvolle Adresse/E-Mail für XRechnung. Zahlungsziel ist optional (leer = 7 Tage). Für den Mailversand optional: **Rechnungsempfänger E-Mail**, **Betreff der Rechnungsmail** und **Text der Rechnungsmail**. Variablen stehen unter [4.8 Rechnungsmail](#48-rechnungsmail).

![Kunden](../images/11-skald-customers.png)

Tab **Artikel/DL**: Dienstleistung (oft Stunde `HUR`) oder Produkt. Ohne SKU vergibt Heimdall die nächste Nummer (`DL-…` / `ART-…`).

![Artikel](../images/12-skald-articles.png)

Tab **Projekte**: Name, Kunde, mindestens eine Leistung, optional Stundenbudget und Zahlungsziel. Vom Projekt aus kannst du eine Rechnung starten.

![Projekte](../images/10-skald-projects.png)

### 4.5 Zeiterfassung

Tab **Zeiten**.

1. **Neue Aufgabe** — Projekt, Dienstleistung, Titel.
2. **Start** / **Pause** — Timer in Segmenten (Icon-Buttons).
3. **Fertig** — Zeiteintrag mit 15-Minuten-Rundung und Stundensatz der Leistung.

**Zeiteinträge**: Filter Offen / Abgerechnet / Alle; nach Kunde gruppiert. Offene Einträge auswählen → **Auswahl in Rechnung überführen**. Bearbeiten per Stift-Icon; Löschen nur in der Maske.

![Zeiten](../images/09-skald-time.png)

### 4.6 Rechnung erstellen

**Variante A — manuell**

1. Tab **Rechnungen** → **Neue Rechnung**.
2. Kunde (oder über Projekt vorgeben), optional Projekt.
3. Positionen hinzufügen (gern aus Artikel/DL).
4. **Zahlungsziel** prüfen oder ändern — daraus ergibt sich **Fällig**.
5. Optional **Per E-Mail** setzen.
6. Speichern, Vorschau prüfen.
7. **Freigeben** — PDF/A ZUGFeRD + XRechnung-XML im Ausgabeordner. Ist **Per E-Mail** gesetzt, öffnet sich die Mail zur Prüfung.

**Variante B — aus Zeiten:** offene Einträge wählen → in Rechnung überführen → freigeben.

**Variante C — vom Projekt:** Rechnungsblatt-Icon am Projekt → Kunde/Projekt vorbelegt.

![Rechnungseditor](../images/13-skald-invoice-editor.png)

### 4.7 Nach der Freigabe

Die Aktionen stehen in Gruppen: **Dokument**, **Versand**, **Zahlung**, **Mahnwesen**, **Korrektur**. Die festgeschriebene PDF bleibt unter den Rechnungsdaten sichtbar; einen Button **PDF-Vorschau** gibt es nach der Freigabe nicht mehr. Bereits erstellte Mahnschreiben lädst du in der Liste **Mahnwesen** unter den Rechnungsdaten.

| Aktion | Bedeutung |
|--------|-----------|
| Im Finder/Explorer zeigen | PDF am Speicherort |
| PDF/A laden | Download |
| Per E-Mail | Nur wenn am Entwurf gesetzt: Dialog mit Empfänger, Betreff, Text und Anhängen. Siehe [4.8](#48-rechnungsmail) |
| Zahlung erfassen | Betrag; Teilzahlung möglich |
| Zahlungserinnerung / 1. Mahnung / 2. Mahnung | Nur bei überfälliger Rechnung mit offenem Betrag, in dieser Reihenfolge. Eigenes PDF im Ausgabeordner. Neue Frist: 7 Tage. Die Rechnungs-PDF bleibt unverändert. Nichts wird automatisch versendet. |
| Stornieren | Storno `{Nummer}-S`. Siehe [4.9](#49-stornieren) |
| Ersatzrechnung | Nur bei stornierter Rechnung. Siehe [4.10](#410-ersatzrechnung) |

Korrekturen laufen über **Stornieren**. Die freigegebene Rechnung bleibt unverändert. Nach dem Storno kannst du eine Ersatzrechnung anlegen.

### 4.8 Rechnungsmail

SMTP steht unter **Einstellungen → E-Mail**: Host, Port, Benutzer, Passwort, Absender-Adresse und optionaler Absendername. Die Absender-Adresse muss eine E-Mail-Adresse sein. Ohne SMTP bleiben Download von PDF/A und XML möglich.

Am Kunden hinterlegst du optional:

- **Rechnungsempfänger E-Mail** — sonst gilt Ansprechpartner- oder Kunden-E-Mail
- **Betreff der Rechnungsmail** und **Text der Rechnungsmail**

Leerer Betreff oder Text nutzt die Vorlage `Rechnung {{invoice_number}}` bzw. den Standardtext mit Rechnungsdatum, Fälligkeit und Betrag. Variablen:

`{{customer_name}}`, `{{invoice_number}}`, `{{issue_date}}`, `{{due_date}}`, `{{period}}`, `{{period_start}}`, `{{period_end}}`, `{{gross}}`, `{{net}}`, `{{currency}}`, `{{subject}}`, `{{seller_name}}`

`{{period}}` wird bei gleichem Monat zu z. B. `Oktober 2026`.

Am Entwurf setzt du **Per E-Mail**. Nach **Freigeben** öffnet sich **Rechnung senden** mit Empfänger, Betreff, Text sowie PDF/A und XRechnung-XML. Du kannst Empfänger, Betreff und Text noch ändern. **Senden** verschickt die Mail und setzt den Status auf **versendet**. **Abbrechen** schließt den Dialog; die freigegebene Rechnung bleibt. Später öffnet **Per E-Mail** in der Gruppe **Versand** denselben Dialog erneut. Stornierte Rechnungen und Entwürfe ohne Freigabe lassen sich nicht mailen.

### 4.9 Stornieren

Freigegebene, versendete oder bezahlte Rechnungen stornierst du unter **Korrektur** mit **Stornieren**. Heimdall fragt nach und erzeugt dann Storno `{Nummer}-S` mit negativen Mengen. Das Original wird **storniert** und bleibt mit seiner PDF/A und XML erhalten. Die zugehörigen Zeiteinträge werden wieder offen. Entwürfe löschst du; eine Storno-Rechnung selbst lässt sich nicht stornieren. Der Vorgang lässt sich nicht rückgängig machen.

Stornierte Rechnungen findest du über den Filter **storniert**.

### 4.10 Ersatzrechnung

Nach dem Storno erscheint an der stornierten Originalrechnung unter **Korrektur** der Button **Ersatzrechnung**. Er legt einen Entwurf an, falls noch keiner offen ist:

- Positionen, Zeiten, Betreff, Leistungszeitraum und Zahlungsziel kommen vom Original
- Rechnungsdatum ist heute; Hinweis `Ersatz zu {Nummer}`
- **Per E-Mail** ist aus; du kannst den Entwurf korrigieren

**Freigeben** vergibt `{Nummer}-2`, danach den nächsten freien Suffix (`-3`, …). Der normale Nummernkreis bleibt unberührt. Gibt es schon einen offenen Ersatz-Entwurf oder eine noch gültige Ersatzrechnung, öffnet der Button diese Rechnung. Nach erneutem Storno der Ersatzrechnung entsteht der nächste Suffix. Eine Storno-Rechnung selbst bekommt keine Ersatzrechnung.

---

## 5. Post (IMAP) {#help-post}

Unter **Post** holt Heimdall die Posteingänge der eingerichteten IMAP-Postfächer. Einstellungen unter **Einstellungen → E-Mail**.

Heimdall liest den Posteingang. Zuerst laufen die Mailregeln, danach die Belegerkennung. Unter **Post → Belege** erscheinen nur Mails, die die KI als Beleg oder Rechnung erkennt. Signaturbilder, Profile, Verträge und Vermittlermails bleiben draußen und im Posteingang, außer eine Regel greift. Die KI liest Absender, Betreff, Mailtext und den Text im PDF. Der grüne Haken und das rote Kreuz trainieren die spätere Erkennung.

Unter **Post → Belege** gehst du die Kandidaten durch. Du siehst den Mailtext (auch HTML) und eine PDF- oder Bildvorschau. Der grüne Haken speichert die Dateien unter `Mail/Belege/<Jahr>/<Monat>/`, verschiebt die Mail in den IMAP-Ordner **Belege** und schreibt den Vorgang ins Journal. Das rote Kreuz lässt die Mail im Posteingang.

![Post — Belege](../images/15-post-receipts.png)

Das **Journal** zeigt ausgeführte Mailregeln und bestätigte Belege. Die Spalten sind Datum, Mail, Regel/Ergebnis und NAS; Mail ist die breite Spalte. Regeln greifen beim Abrufen und über **Regeln ausführen**, ohne KI. Eine Regel zum Ablegen speichert die Mail auf der NAS, setzt im Posteingang eine grüne Flagge und verschiebt die Mail nicht. In Apple Mail erscheint die grüne Flagge; ein intelligentes Postfach kann nach **Flagge ist grün** filtern. Eine Löschregel verschiebt die Mail in den Server-Papierkorb (IMAP Trash/Bin bzw. Gelöscht). Ein Klick auf den Betreff öffnet die Mail im Standard-Mailprogramm über die Message-ID.

![Post — Journal](../images/16-post-journal.png)

Vermittlermails legt Heimdall nicht automatisch ab. Dafür brauchst du eine Regel, zum Beispiel nach Domain oder Betreff `Projektanfrage`, mit Aktion **auf NAS ablegen**.

Unter **Einstellungen → E-Mail** legst du den Belegordner, den IMAP-Ordner **Belege**, den Papierkorb (leer oder **Gelöscht** = Server-Trash) sowie die Mailregeln fest. Eine Regel prüft Absender, Domain, Betreff und Mailtext. Nach dem Bearbeiten die Einstellungen speichern.

---

## 6. Suche (Kopfzeile) {#help-search}

Das Suchfeld sitzt dauerhaft in der **Kopfzeile**; **Typ-Filter** liegen darüber.

- Wörter = **UND**
- Wildcards: `Mega*`, `*rechnung`, `a?cme`
- Filter: `type:tax` (englische Typen!), `tag:…`, `path:…`, `archived:yes`
- Bei **Überall** zusätzlich SKALD: Rechnungen, Kunden, Projekte, Artikel/DL, Aufgaben, Zeiten — Klick öffnet den Eintrag unter Rechnungen
- Ordner-Kontext und `path:` / `archived:yes` beschränken die Suche auf Dateien

![Suche](../images/03-search.png)

---

## 7. Einstellungen {#help-settings}

| Bereich | Inhalt |
|---------|--------|
| Sprache | UI-Sprache (oben im Drawer) |
| **Archiv** | Auto-Archiv, Intervall, Archiv-Ordner |
| **E-Mail** | SMTP zum Versenden; IMAP-Postfächer, Belegordner, IMAP-Ordner Belege, Papierkorb, Mailregeln |
| **Rechnungen** | Absender, Layout, Nummern, Ordner & Import |

Nummernkreise getrennt für Rechnungen, Artikel und Dienstleistungen.

![Einstellungen](../images/07-settings.png)

![Einstellungen — Postfächer](../images/18-settings-mailboxes.png)

![Einstellungen — Mailregeln](../images/17-settings-mail-rules.png)

---

## 8. Installation und Konfiguration

Kurzüberblick. Details: Root-[`README.md`](../../README.md).

```bash
cp config.example.yaml config.yaml
go run ./cmd/heimdall -config config.yaml
# oder: make build && ./build/heimdall -config config.yaml
```

Docker: `docker compose up --build`.

Wichtige Keys: `watch.paths`, `http.addr`, `huginn.*`, `muninn.archive_*`, `smtp`, `skald.enabled` / `output_dir`.

Für die Analyse typischerweise **Kronk** oder **Ollama**, optional Poppler/Tesseract. Daten und Versionen liegen unter `.heimdall/` neben deinen Dateien.
