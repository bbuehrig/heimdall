#!/usr/bin/env python3
"""Create a fake Heimdall data tree for handbook screenshots (no real PII)."""
from __future__ import annotations

import hashlib
import json
import os
import shutil
import uuid
from datetime import datetime, timedelta, timezone
from email.message import EmailMessage
from pathlib import Path

ROOT = Path("/tmp/heimdall-demo-data")
DOCS = ROOT / ".heimdall" / "docs"
VERS = ROOT / ".heimdall" / "versions"

# Samples with archived=True are written under Archiv/ and flagged in the sidecar.
SAMPLES = [
    {
        "path": "Rechnungen/2024/2024-03-12 Rechnung Harbor Supplies.pdf",
        "type": "invoice",
        "title": "Rechnung R-10428 – Harbor Supplies an Nordlicht GmbH",
        "tags": ["rechnung", "einkauf"],
        "summary": "Lieferung Büromaterial und IT-Zubehör für März 2024.",
        "extracted": {
            "vendor": "Harbor Supplies GmbH",
            "customer": "Nordlicht GmbH",
            "date": "2024-03-12",
            "amount": "1284.50",
            "currency": "EUR",
            "invoice_number": "R-10428",
            "iban": "DE02120300000000202051",
        },
        "text": "Rechnung R-10428\nHarbor Supplies GmbH\nAn: Nordlicht GmbH\nBetrag: 1.284,50 EUR\nIBAN DE02 1203 0000 0000 2020 51\n",
    },
    {
        "path": "Rechnungen/2024/2024-02-01 Rechnung Contoso Cloud.pdf",
        "type": "invoice",
        "title": "Rechnung INV-8891 – Contoso Cloud an Nordlicht GmbH",
        "tags": ["rechnung", "saas"],
        "summary": "Monatsabo für Contoso Cloud Business.",
        "extracted": {
            "vendor": "Contoso Cloud Ltd",
            "customer": "Nordlicht GmbH",
            "date": "2024-02-01",
            "amount": "89.00",
            "currency": "EUR",
            "invoice_number": "INV-8891",
            "iban": "",
        },
        "text": "Invoice INV-8891 Contoso Cloud Business 89.00 EUR\n",
    },
    {
        "path": "Bank/Kontoauszug/Konto_Demo-Auszug_2024_003.pdf",
        "type": "bank",
        "title": "Kontoauszug 3/2024 – Musterbank Nord",
        "tags": ["kontoauszug", "bank"],
        "summary": "Monatlicher Kontoauszug des Geschäftskontos.",
        "extracted": {
            "vendor": "Musterbank Nord",
            "customer": "Nordlicht GmbH",
            "date": "2024-03-31",
            "amount": "",
            "currency": "EUR",
            "invoice_number": "",
            "iban": "DE89370400440532013000",
        },
        "text": "Kontoauszug 3/2024\nMusterbank Nord\nIBAN DE89 3704 0044 0532 0130 00\n",
    },
    {
        "path": "Steuer/Finanzamt/2024-04-02 Einkommensteuerbescheid 2023.pdf",
        "type": "tax",
        "title": "Einkommensteuerbescheid 2023",
        "tags": ["steuer", "bescheid"],
        "summary": "Bescheid über Einkommensteuer für das Jahr 2023.",
        "extracted": {
            "vendor": "Finanzamt Beispielstadt",
            "customer": "Nordlicht GmbH",
            "date": "2024-04-02",
            "amount": "0.00",
            "currency": "EUR",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Finanzamt Beispielstadt\nEinkommensteuerbescheid 2023\n",
    },
    {
        "path": "Steuer/Finanzamt/2024-01-15 Umsatzsteuer-Voranmeldung Q4.pdf",
        "type": "tax",
        "title": "Umsatzsteuer-Voranmeldung Q4 2023",
        "tags": ["steuer", "umsatzsteuer"],
        "summary": "Voranmeldung Umsatzsteuer viertes Quartal 2023.",
        "extracted": {
            "vendor": "Finanzamt Beispielstadt",
            "customer": "Nordlicht GmbH",
            "date": "2024-01-15",
            "amount": "",
            "currency": "EUR",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Umsatzsteuer-Voranmeldung Q4 2023\n",
    },
    {
        "path": "Vertraege/2023-11-01 Rahmenvertrag Fabrikam.pdf",
        "type": "contract",
        "title": "Vertrag – Fabrikam / Nordlicht GmbH",
        "tags": ["vertrag", "rahmen"],
        "summary": "Rahmenvertrag über Beratungsleistungen.",
        "extracted": {
            "vendor": "Fabrikam Consulting",
            "customer": "Nordlicht GmbH",
            "date": "2023-11-01",
            "amount": "",
            "currency": "",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Rahmenvertrag zwischen Fabrikam Consulting und Nordlicht GmbH\n",
        "archived": True,
    },
    {
        "path": "Post/2024-03-20 Anschreiben Musterversicherung.pdf",
        "type": "letter",
        "title": "Anpassung Ihrer Police – Sehr geehrte Damen und Herren",
        "tags": ["brief", "versicherung"],
        "summary": "Informationsschreiben zur Anpassung einer bestehenden Police.",
        "extracted": {
            "vendor": "Musterversicherung AG",
            "customer": "Nordlicht GmbH",
            "date": "2024-03-20",
            "amount": "",
            "currency": "",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Thema: Anpassung Ihrer Police\nSehr geehrte Damen und Herren,\nwir informieren Sie über eine Anpassung.\n",
    },
    {
        "path": "HR/CV/Demo_Kandidatendeckblatt.docx",
        "type": "recruiting",
        "title": "Kandidatendeckblatt – Alex Beispiel",
        "tags": ["recruiting", "bewerbung", "cv"],
        "summary": "Deckblatt mit Kontaktdaten und Profil für Freelancer-Einsatz.",
        "extracted": {
            "vendor": "TalentPool Demo",
            "customer": "Alex Beispiel",
            "date": "2024-02-10",
            "amount": "",
            "currency": "",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Kandidatendeckblatt\nName: Alex Beispiel\nRolle: Fullstack Developer\n",
    },
    {
        "path": "Belege/2024-03-05 Quittung Parkhaus.pdf",
        "type": "receipt",
        "title": "Quittung – City Parkhaus (12.50 EUR)",
        "tags": ["quittung", "reise"],
        "summary": "Parkbeleg für Kundentermin.",
        "extracted": {
            "vendor": "City Parkhaus GmbH",
            "customer": "",
            "date": "2024-03-05",
            "amount": "12.50",
            "currency": "EUR",
            "invoice_number": "Q-55201",
            "iban": "",
        },
        "text": "QUITTUNG Nr. Q-55201\nCity Parkhaus GmbH\n12,50 EUR\n",
    },
    {
        "path": "Angebote/2024-02-18 Angebot Workstation.pdf",
        "type": "other",
        "title": "Angebot Workstation – ByteWerk",
        "tags": ["angebot"],
        "summary": "Kostenvoranschlag für eine Entwickler-Workstation.",
        "extracted": {
            "vendor": "ByteWerk GmbH",
            "customer": "Nordlicht GmbH",
            "date": "2024-02-18",
            "amount": "2499.00",
            "currency": "EUR",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Typ: angebot\nAngebot Workstation 2.499,00 EUR\nByteWerk GmbH an Nordlicht GmbH\n",
    },
    {
        "path": "Rechnungen/2022/2022-06-15 Rechnung Old Vendor.pdf",
        "type": "invoice",
        "title": "Rechnung OV-2206 – Old Vendor an Nordlicht GmbH",
        "tags": ["rechnung", "archiv"],
        "summary": "Ältere Lieferantenrechnung aus 2022 (Demo-Archiv).",
        "extracted": {
            "vendor": "Old Vendor GmbH",
            "customer": "Nordlicht GmbH",
            "date": "2022-06-15",
            "amount": "420.00",
            "currency": "EUR",
            "invoice_number": "OV-2206",
            "iban": "",
        },
        "text": "Rechnung OV-2206\nOld Vendor GmbH\n420,00 EUR\n",
        "archived": True,
    },
    {
        "path": "Steuer/Finanzamt/2021-05-10 Einkommensteuerbescheid 2020.pdf",
        "type": "tax",
        "title": "Einkommensteuerbescheid 2020",
        "tags": ["steuer", "bescheid", "archiv"],
        "summary": "Älterer Steuerbescheid (Demo-Archiv).",
        "extracted": {
            "vendor": "Finanzamt Beispielstadt",
            "customer": "Nordlicht GmbH",
            "date": "2021-05-10",
            "amount": "0.00",
            "currency": "EUR",
            "invoice_number": "",
            "iban": "",
        },
        "text": "Finanzamt Beispielstadt\nEinkommensteuerbescheid 2020\n",
        "archived": True,
    },
]


def demo_pdf(title: str, lines: list[str]) -> bytes:
    """Tiny one-page PDF with fake invoice text (no real PII)."""
    content_lines = ["BT", "/F1 16 Tf", "50 760 Td", f"({title}) Tj", "/F1 11 Tf"]
    for line in lines:
        safe = line.replace("\\", "\\\\").replace("(", "\\(").replace(")", "\\)")
        content_lines.append("0 -18 Td")
        content_lines.append(f"({safe}) Tj")
    content_lines.append("ET")
    stream = "\n".join(content_lines).encode("latin-1", "replace")
    objects = [
        b"<< /Type /Catalog /Pages 2 0 R >>",
        b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
        b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
        b"<< /Length %d >>\nstream\n" % len(stream) + stream + b"\nendstream",
        b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
    ]
    out = bytearray(b"%PDF-1.4\n")
    offsets = [0]
    for i, obj in enumerate(objects, start=1):
        offsets.append(len(out))
        out.extend(f"{i} 0 obj\n".encode("ascii"))
        out.extend(obj)
        out.extend(b"\nendobj\n")
    xref = len(out)
    out.extend(f"xref\n0 {len(objects) + 1}\n".encode("ascii"))
    out.extend(b"0000000000 65535 f \n")
    for off in offsets[1:]:
        out.extend(f"{off:010d} 00000 n \n".encode("ascii"))
    out.extend(
        f"trailer\n<< /Size {len(objects) + 1} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode("ascii")
    )
    return bytes(out)


def write_pending_receipt(
    pending: Path,
    *,
    rec_id: str,
    mailbox_id: str,
    mailbox: str,
    uid: int,
    from_name: str,
    from_email: str,
    subject: str,
    date: datetime,
    html: str,
    text: str,
    filename: str,
    pdf: bytes,
) -> None:
    message_id = f"<{rec_id}@nordlicht.example>"
    msg = EmailMessage()
    msg["From"] = f"{from_name} <{from_email}>"
    msg["To"] = "rechnung@nordlicht.example"
    msg["Subject"] = subject
    msg["Date"] = date.strftime("%a, %d %b %Y %H:%M:%S +0000")
    msg["Message-Id"] = message_id
    msg.set_content(text)
    msg.add_alternative(html, subtype="html")
    msg.add_attachment(pdf, maintype="application", subtype="pdf", filename=filename)
    raw = msg.as_bytes()
    (pending / f"{rec_id}.eml").write_bytes(raw)
    (pending / f"{rec_id}-0.bin").write_bytes(pdf)
    item = {
        "id": rec_id,
        "mailbox_id": mailbox_id,
        "mailbox": mailbox,
        "message_id": message_id,
        "uid": uid,
        "from": f"{from_name} <{from_email}>",
        "from_email": from_email,
        "subject": subject,
        "date": date.isoformat().replace("+00:00", "Z"),
        "text": text,
        "html": html,
        "attachments": [
            {
                "index": 0,
                "filename": filename,
                "content_type": "application/pdf",
                "size": len(pdf),
            }
        ],
    }
    (pending / f"{rec_id}.json").write_text(json.dumps(item, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def seed_mail_demo(now: datetime) -> None:
    meta = ROOT / ".heimdall"
    pending = meta / "post" / "pending"
    pending.mkdir(parents=True, exist_ok=True)
    mailbox_id = "demo-mailbox-nordlicht"
    mailbox = "Nordlicht Buchhaltung"

    smtp = {
        "host": "smtp.nordlicht.example",
        "port": 587,
        "user": "rechnung@nordlicht.example",
        "password": "demo-not-a-real-password",
        "from": "rechnung@nordlicht.example",
        "from_name": "Nordlicht GmbH",
    }
    (meta / "smtp_settings.json").write_text(json.dumps(smtp, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    settings = {
        "enabled": False,
        "poll_every": "5m",
        "save_mail_copy": True,
        "dirs": {
            "root": "Mail",
            "intermediary": "Vermittler",
            "correspondence": "Korrespondenz",
            "receipts": "Belege",
            "receipt_mails": "Belege/Mails",
            "important": "Wichtig",
        },
        "folders": {
            "filed": "Heimdall/Abgelegt",
            "important": "Heimdall/Wichtig",
            "review": "Heimdall/Pruefen",
            "unimportant": "Heimdall/Unwichtig",
            "delete": "Gelöscht",
            "receipts": "Belege",
        },
        "mailboxes": [
            {
                "id": mailbox_id,
                "name": mailbox,
                "host": "mail.nordlicht.example",
                "port": 993,
                "tls": True,
                "user": "rechnung@nordlicht.example",
                "password": "demo-not-a-real-password",
                "inbox": "INBOX",
                "enabled": True,
            }
        ],
        "rules": [
            {
                "id": "demo-rule-steuer",
                "name": "Steuerberater",
                "enabled": True,
                "domain": "steuerkanzlei.example",
                "action": "file",
                "folder": "Mail/Steuerberater",
            },
            {
                "id": "demo-rule-wordpress",
                "name": "WordPress",
                "enabled": True,
                "subject": "WordPress",
                "action": "delete",
            },
            {
                "id": "demo-rule-vermittler",
                "name": "Vermittler",
                "enabled": True,
                "subject": "Projektanfrage",
                "action": "file",
                "folder": "Mail/Vermittler",
            },
        ],
    }
    (meta / "imap_settings.json").write_text(json.dumps(settings, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    harbor_pdf = demo_pdf(
        "Rechnung R-10428",
        ["Harbor Supplies GmbH", "An: Nordlicht GmbH", "Betrag: 1.284,50 EUR", "Datum: 12.03.2026"],
    )
    cloud_pdf = demo_pdf(
        "Invoice INV-8891",
        ["Contoso Cloud Ltd", "Nordlicht GmbH", "89.00 EUR", "01.02.2026"],
    )
    html = (
        "<html><body><p>Guten Tag,</p>"
        "<p>anbei die Rechnung <strong>R-10428</strong> fuer die Maerz-Lieferung.</p>"
        "<p>Mit freundlichen Gruessen<br>Harbor Supplies GmbH</p></body></html>"
    )
    write_pending_receipt(
        pending,
        rec_id="demo-rcpt-harbor",
        mailbox_id=mailbox_id,
        mailbox=mailbox,
        uid=101,
        from_name="Harbor Supplies GmbH",
        from_email="rechnung@harbor.example",
        subject="Rechnung R-10428 Maerz 2026",
        date=now - timedelta(hours=5),
        html=html,
        text="Guten Tag, anbei die Rechnung R-10428 fuer die Maerz-Lieferung.",
        filename="Rechnung-R-10428.pdf",
        pdf=harbor_pdf,
    )
    write_pending_receipt(
        pending,
        rec_id="demo-rcpt-cloud",
        mailbox_id=mailbox_id,
        mailbox=mailbox,
        uid=102,
        from_name="Contoso Cloud",
        from_email="billing@contoso.example",
        subject="Invoice INV-8891 Contoso Cloud",
        date=now - timedelta(days=1, hours=2),
        html="<html><body><p>Please find invoice INV-8891 attached.</p></body></html>",
        text="Please find invoice INV-8891 attached.",
        filename="INV-8891.pdf",
        pdf=cloud_pdf,
    )

    journal = [
        {
            "id": "demo-journal-receipt",
            "mailbox_id": mailbox_id,
            "mailbox": mailbox,
            "message_id": "<demo-journal-receipt@nordlicht.example>",
            "uid": 90,
            "from": "Fabrikam Billing <billing@fabrikam.example>",
            "from_email": "billing@fabrikam.example",
            "subject": "Rechnung FK-2201 Beratung Februar",
            "date": (now - timedelta(days=2)).isoformat().replace("+00:00", "Z"),
            "class": "receipt",
            "reason": "receipt:confirmed",
            "imap_folder": "Belege",
            "paths": ["Mail/Belege/2026/03/FK-2201.pdf"],
            "rule": "Beleg",
            "action": "receipt",
            "result": "filed",
            "processed_at": (now - timedelta(days=2, hours=-1)).isoformat().replace("+00:00", "Z"),
        },
        {
            "id": "demo-journal-file",
            "mailbox_id": mailbox_id,
            "mailbox": mailbox,
            "message_id": "<demo-journal-file@nordlicht.example>",
            "uid": 91,
            "from": "Kanzlei Nord <info@steuerkanzlei.example>",
            "from_email": "info@steuerkanzlei.example",
            "subject": "Unterlagen Umsatzsteuer Februar 2026",
            "date": (now - timedelta(days=1, hours=4)).isoformat().replace("+00:00", "Z"),
            "class": "correspondence",
            "reason": "rule:Steuerberater",
            "imap_folder": "Heimdall/Abgelegt",
            "paths": ["Mail/Steuerberater/2026-03-21 Unterlagen Umsatzsteuer Februar 2026.eml"],
            "rule": "Steuerberater",
            "action": "file",
            "result": "filed",
            "processed_at": (now - timedelta(days=1, hours=3)).isoformat().replace("+00:00", "Z"),
        },
        {
            "id": "demo-journal-delete",
            "mailbox_id": mailbox_id,
            "mailbox": mailbox,
            "message_id": "<demo-journal-delete@nordlicht.example>",
            "uid": 92,
            "from": "WordPress <wordpress@blog.example>",
            "from_email": "wordpress@blog.example",
            "subject": "[WordPress] Plugin aktualisiert",
            "date": (now - timedelta(hours=8)).isoformat().replace("+00:00", "Z"),
            "class": "delete",
            "reason": "rule:WordPress",
            "imap_folder": "Gelöscht",
            "rule": "WordPress",
            "action": "delete",
            "result": "deleted",
            "processed_at": (now - timedelta(hours=7)).isoformat().replace("+00:00", "Z"),
        },
    ]
    journal_path = meta / "post" / "journal.jsonl"
    journal_path.write_text("".join(json.dumps(row, ensure_ascii=False) + "\n" for row in journal), encoding="utf-8")


def main() -> None:
    if ROOT.exists():
        shutil.rmtree(ROOT)
    DOCS.mkdir(parents=True)
    VERS.mkdir(parents=True)

    now = datetime.now(timezone.utc)
    archived_n = 0
    for i, sample in enumerate(SAMPLES):
        pre_path = sample["path"]
        is_archived = bool(sample.get("archived"))
        rel = f"Archiv/{pre_path}" if is_archived else pre_path
        abs_path = ROOT / rel
        abs_path.parent.mkdir(parents=True, exist_ok=True)
        body = sample["text"].encode("utf-8")
        # Store as .txt content but keep display name from path for UI realism.
        # Use the extension from path; write UTF-8 bytes (UI only needs metadata + name).
        abs_path.write_bytes(body if abs_path.suffix.lower() in {".txt", ".md"} else body)
        digest = hashlib.sha256(body).hexdigest()
        doc_id = str(uuid.uuid4())
        created = now - timedelta(days=len(SAMPLES) - i)
        if is_archived:
            # Older ingest dates so age rules look realistic in Settings screenshots.
            created = now - timedelta(days=900 + i * 30)
        updated = created + timedelta(hours=2)
        analysis = {
            "provider": "demo",
            "model": "demo",
            "analyzed_at": updated.isoformat().replace("+00:00", "Z"),
            "doc_type": sample["type"],
            "title": sample["title"],
            "summary": sample["summary"],
            "full_text": sample["text"],
            "tags": sample["tags"],
            "extracted": sample["extracted"],
            "language": "de",
            "confidence": 0.92,
        }
        doc = {
            "id": doc_id,
            "relative_path": rel,
            "file_name": Path(rel).name,
            "content_type": "application/pdf" if rel.lower().endswith(".pdf") else "application/octet-stream",
            "current_hash": digest,
            "version_count": 1,
            "size_bytes": len(body),
            "created_at": created.isoformat().replace("+00:00", "Z"),
            "updated_at": updated.isoformat().replace("+00:00", "Z"),
            "tags": sample["tags"],
            "doc_type": sample["type"],
            "title": sample["title"],
            "summary": sample["summary"],
            "extracted": sample["extracted"],
            "plain_text": sample["text"],
            "plain_text_source": "demo",
            "analysis": analysis,
            "needs_analyze": False,
        }
        if is_archived:
            archived_at = (now - timedelta(days=14 + i)).isoformat().replace("+00:00", "Z")
            doc["archived"] = True
            doc["archived_at"] = archived_at
            doc["pre_archive_path"] = pre_path
            archived_n += 1
        (DOCS / f"{doc_id}.json").write_text(json.dumps(doc, ensure_ascii=False, indent=2), encoding="utf-8")
        # minimal version snapshot copy
        vdir = VERS / doc_id
        vdir.mkdir(parents=True, exist_ok=True)
        stamp = updated.strftime("%Y%m%dT%H%M%SZ")
        (vdir / f"{stamp}-{digest[:12]}{abs_path.suffix}").write_bytes(body)

    archive_settings = {
        "auto_archive": False,
        "auto_archive_every": "24h",
        "archive_dir": "Archiv",
        "archive_rules": [
            {"doc_types": ["invoice", "receipt"], "older_than": "365d"},
            {"doc_types": ["tax", "contract"], "older_than": "10y"},
        ],
    }
    (ROOT / ".heimdall" / "archive_settings.json").write_text(
        json.dumps(archive_settings, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )

    # --- SKALD demo master data (fake names only) ---
    skald = ROOT / ".heimdall" / "skald"
    for sub in ("customers", "articles", "projects", "invoices", "tasks", "time_entries"):
        (skald / sub).mkdir(parents=True, exist_ok=True)

    cust_id = "demo-cust-nordlicht"
    art_svc = "demo-art-beratung"
    art_prod = "demo-art-domain"
    proj_id = "demo-proj-website"
    task_id = "demo-task-redesign"
    te_id = "demo-te-1"
    inv_draft = "demo-inv-draft"
    inv_overdue = "demo-inv-overdue"

    def write_skald(rel: str, obj: dict) -> None:
        (skald / rel).write_text(json.dumps(obj, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    write_skald(
        "seller.json",
        {
            "name": "Nordlicht GmbH",
            "street": "Hafenstraße 12",
            "postal_code": "20457",
            "city": "Hamburg",
            "country_code": "DE",
            "email": "rechnung@nordlicht.example",
            "vat_id": "DE123456789",
            "iban": "DE89370400440532013000",
            "bic": "COBADEFFXXX",
            "show_sender_line": True,
            "show_logo": False,
            "default_tax_rate": "19",
            "tax_rates": ["0", "7", "19"],
            "default_currency": "EUR",
            "payment_means_code": "30",
            "intro_text": "vielen Dank für Ihren Auftrag.",
            "payment_text": "Bitte überweisen Sie den Betrag innerhalb von 14 Tagen.",
            "closing_name": "Nordlicht GmbH",
        },
    )
    write_skald(
        "series.json",
        {
            "prefix": "R",
            "pattern": "{prefix}-{#####}",
            "next_number": 100,
            "year_reset": False,
            "product": {"prefix": "ART", "pattern": "{prefix}-{####}", "next_number": 1},
            "service": {"prefix": "DL", "pattern": "{prefix}-{####}", "next_number": 1},
        },
    )
    write_skald("settings.json", {"output_dir": "Ausgangsrechnungen"})
    write_skald(
        f"customers/{cust_id}.json",
        {
            "id": cust_id,
            "number": "K-00001",
            "name": "Hafen Contoso AG",
            "street": "Kaiweg 3",
            "postal_code": "20459",
            "city": "Hamburg",
            "country_code": "DE",
            "email": "einkauf@contoso.example",
            "invoice_email": "rechnung@contoso.example",
            "invoice_mail_subject": "Rechnung {{invoice_number}} für {{period}}",
            "invoice_mail_body": "Guten Tag {{customer_name}},\n\nanbei die Rechnung {{invoice_number}} für {{period}}.\n\nMit freundlichen Grüßen\n{{seller_name}}\n",
            "vat_id": "DE987654321",
            "payment_terms_days": 14,
            "created_at": now.isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    write_skald(
        f"articles/{art_svc}.json",
        {
            "id": art_svc,
            "kind": "service",
            "sku": "DL-0001",
            "description": "Beratung Web",
            "unit": "HUR",
            "unit_price": "95.00",
            "tax_rate": "19",
            "tax_category": "S",
            "created_at": now.isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    write_skald(
        f"articles/{art_prod}.json",
        {
            "id": art_prod,
            "kind": "product",
            "sku": "ART-0001",
            "description": "Domain .de (Jahr)",
            "unit": "C62",
            "unit_price": "12.50",
            "tax_rate": "19",
            "tax_category": "S",
            "created_at": now.isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    write_skald(
        f"projects/{proj_id}.json",
        {
            "id": proj_id,
            "name": "Website Redesign",
            "customer_id": cust_id,
            "article_ids": [art_svc, art_prod],
            "budget_qty": "40",
            "budget_unit": "HUR",
            "created_at": now.isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    started = now - timedelta(hours=3)
    stopped = now - timedelta(hours=1, minutes=45)
    write_skald(
        f"tasks/{task_id}.json",
        {
            "id": task_id,
            "project_id": proj_id,
            "customer_id": cust_id,
            "service_article_id": art_svc,
            "title": "Startseite Layout",
            "status": "open",
            "segments": [
                {
                    "started_at": (started - timedelta(days=1)).isoformat().replace("+00:00", "Z"),
                    "stopped_at": (started - timedelta(days=1) + timedelta(hours=1, minutes=20)).isoformat().replace(
                        "+00:00", "Z"
                    ),
                }
            ],
            "created_at": (now - timedelta(days=1)).isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    write_skald(
        f"time_entries/{te_id}.json",
        {
            "id": te_id,
            "task_id": "demo-task-done",
            "project_id": proj_id,
            "customer_id": cust_id,
            "service_article_id": art_svc,
            "title": "Kickoff Workshop",
            "started_at": started.isoformat().replace("+00:00", "Z"),
            "stopped_at": stopped.isoformat().replace("+00:00", "Z"),
            "minutes": 90,
            "billable": True,
            "created_at": stopped.isoformat().replace("+00:00", "Z"),
            "updated_at": stopped.isoformat().replace("+00:00", "Z"),
        },
    )
    write_skald(
        f"invoices/{inv_draft}.json",
        {
            "id": inv_draft,
            "status": "draft",
            "customer_id": cust_id,
            "project_id": proj_id,
            "currency": "EUR",
            "issue_date": now.strftime("%Y-%m-%d"),
            "due_date": (now + timedelta(days=14)).strftime("%Y-%m-%d"),
            "payment_terms_days": 14,
            "subject": "Website Redesign — März",
            "send_email": True,
            "lines": [
                {
                    "article_id": art_svc,
                    "description": "Kickoff Workshop",
                    "quantity": "1.5",
                    "unit": "HUR",
                    "unit_price": "95.00",
                    "tax_rate": "19",
                    "tax_category": "S",
                    "time_entry_ids": [te_id],
                },
                {
                    "article_id": art_prod,
                    "description": "Domain .de (Jahr)",
                    "quantity": "1",
                    "unit": "C62",
                    "unit_price": "12.50",
                    "tax_rate": "19",
                    "tax_category": "S",
                },
            ],
            "totals": {"net": "155.00", "tax": "29.45", "gross": "184.45"},
            "artifacts": {},
            "created_at": now.isoformat().replace("+00:00", "Z"),
            "updated_at": now.isoformat().replace("+00:00", "Z"),
        },
    )
    overdue_issue = now - timedelta(days=21)
    overdue_due = now - timedelta(days=7)
    write_skald(
        f"invoices/{inv_overdue}.json",
        {
            "id": inv_overdue,
            "status": "sent",
            "number": "R-00098",
            "customer_id": cust_id,
            "project_id": proj_id,
            "currency": "EUR",
            "issue_date": overdue_issue.strftime("%Y-%m-%d"),
            "due_date": overdue_due.strftime("%Y-%m-%d"),
            "payment_terms_days": 14,
            "subject": "Website Redesign — Februar",
            "immutable": True,
            "lines": [
                {
                    "article_id": art_svc,
                    "description": "Beratung Web",
                    "quantity": "8",
                    "unit": "HUR",
                    "unit_price": "95.00",
                    "tax_rate": "19",
                    "tax_category": "S",
                }
            ],
            "totals": {"net": "760.00", "tax": "144.40", "gross": "904.40"},
            "artifacts": {},
            "created_at": overdue_issue.isoformat().replace("+00:00", "Z"),
            "updated_at": overdue_due.isoformat().replace("+00:00", "Z"),
        },
    )

    seed_mail_demo(now)

    cfg = Path("/tmp/heimdall-demo-config.yaml")
    cfg.write_text(
        f"""data_dir: {ROOT}

http:
  addr: "127.0.0.1:8788"

watch:
  paths: []
  poll_interval: 30s
  debounce: 1500ms
  use_fsnotify: false
  ignore_patterns:
    - ".heimdall"
    - ".DS_Store"
    - "Archiv"
    - "Ausgangsrechnungen"

muninn:
  archive_dir: Archiv
  auto_archive: false
  auto_archive_every: 24h
  archive_rules:
    - doc_types: [invoice, receipt]
      older_than: 365d
    - doc_types: [tax, contract]
      older_than: 10y

huginn:
  enabled: false
  provider: ollama
  ollama_url: "http://127.0.0.1:11434"
  vision_model: llama3.2-vision:11b
  text_model: llama3.2:3b
  timeout: 60s
  max_pages: 2
  workers: 1
  correct_ocr: false

skald:
  enabled: true
  output_dir: Ausgangsrechnungen

log:
  level: warn
""",
        encoding="utf-8",
    )
    print("demo root", ROOT)
    print("docs", len(list(DOCS.glob("*.json"))), "archived", archived_n)
    print("skald customers/articles/projects seeded")
    print("imap demo mailbox, pending receipts, journal seeded")
    print("config", cfg)


if __name__ == "__main__":
    main()
