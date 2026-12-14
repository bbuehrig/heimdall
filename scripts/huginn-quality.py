#!/usr/bin/env python3
"""Sample HUGINN quality against bench filename / Typ hints via the live API."""

from __future__ import annotations

import collections
import json
import pathlib
import sys
import urllib.request

API = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8787"

HINT = {
    "rechnung": "invoice",
    "invoice": "invoice",
    "beleg": "receipt",
    "quittung": "receipt",
    "receipt": "receipt",
    "brief": "letter",
    "letter": "letter",
    "vertrag": "contract",
    "contract": "contract",
    "haftpflicht": "contract",
    "versicherungsschein": "contract",
    "kontoauszug": "bank",
    "bank": "bank",
    "lebenslauf": "recruiting",
    "kandidatendeckblatt": "recruiting",
    "bewerbung": "recruiting",
    "bescheid": "tax",
    "steuererkl": "tax",
    "einkommensteuer": "tax",
    "umsatzsteuer": "tax",
    "finanzamt": "tax",
    "notiz": "other",
    "memo": "other",
    "angebot": "other",
    "protokoll": "other",
    "wissenswertes": "other",
    "rundschreiben": "other",
    "sepa-mandat": "other",
    "sepa_mandat": "other",
}


def hint_from_name(path: str):
    name = pathlib.Path(path or "").name.lower()
    for key, expect in HINT.items():
        if key in name:
            return key, expect
    return None, None


def main() -> int:
    docs = json.load(urllib.request.urlopen(f"{API}/api/documents"))
    by_hint = collections.Counter()
    type_by_hint = collections.defaultdict(collections.Counter)
    field_empty_invoice = collections.Counter()
    mismatches = []
    confs = []

    for d in docs:
        path = d.get("relative_path") or d.get("file_name") or ""
        norm = path.replace("\\", "/")
        # Default: bench + echtdata. Pass scope as 2nd arg: bench|echtdata|all
        scope = sys.argv[2] if len(sys.argv) > 2 else "all"
        if scope == "bench" and "bench/" not in norm:
            continue
        if scope == "echtdata" and "echtdata/" not in norm:
            continue
        if scope == "all" and "bench/" not in norm and "echtdata/" not in norm:
            continue
        key, expect = hint_from_name(path)
        if not key:
            continue
        by_hint[key] += 1
        dt = (d.get("doc_type") or "other").lower()
        type_by_hint[key][dt] += 1
        a = d.get("analysis") or {}
        c = a.get("confidence")
        if isinstance(c, (int, float)):
            confs.append(float(c))
        ext = d.get("extracted") or a.get("extracted") or {}
        if expect == "invoice":
            for k in ("vendor", "customer", "date", "amount", "currency", "invoice_number", "iban"):
                if not str(ext.get(k) or "").strip():
                    field_empty_invoice[k] += 1
        if expect and dt != expect:
            mismatches.append((path, key, expect, dt, ext.get("vendor"), ext.get("invoice_number")))

    print(f"API {API}")
    print(f"bench-hinted docs: {sum(by_hint.values())}")
    if confs:
        print(f"confidence mean={sum(confs)/len(confs):.3f} min={min(confs):.3f} max={max(confs):.3f}")

    print("\nAccuracy by filename hint:")
    clear_ok = clear_n = 0
    for key in sorted(by_hint):
        expect = HINT[key]
        dist = type_by_hint[key]
        n = sum(dist.values())
        ok = dist.get(expect, 0)
        print(f"  {key:12} expect={expect:8} n={n:4} acc={ok/n:6.1%}  {dict(dist.most_common(4))}")
        if key in ("rechnung", "brief", "vertrag", "beleg", "quittung", "invoice", "letter", "contract"):
            clear_ok += ok
            clear_n += n

    if clear_n:
        print(f"\nClear-label accuracy: {clear_ok}/{clear_n} = {clear_ok/clear_n:.1%}")
    n_inv = by_hint.get("rechnung", 0) + by_hint.get("invoice", 0)
    print(f"Empty fields on invoice-hinted (n={n_inv}): {dict(field_empty_invoice)}")
    print(f"Mismatches: {len(mismatches)}")
    for row in mismatches[:15]:
        print(" ", row)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
