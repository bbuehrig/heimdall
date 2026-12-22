package huginn

import (
	"strings"
	"testing"

	"heimdall/internal/storage"
)

func TestEnrichBundesanzeigerLayout(t *testing.T) {
	text := `
_____                 #####Rechnung~97767592~101679797~05.02.26
Bundesanzeiger Verlag GmbH - Postfach 100534 - 50445 Köln
2bconsult GmbH
Rechnungsnummer              Kundennummer                  Rechnungsdatum
97767592                      101679797                       05.02.2026        Rechnung
Gesamtbetrag 41,30 €
`
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.8,
		Language:   "de",
		Extracted:  map[string]string{},
		Title:      "26 B001 101679797 97767592",
	}
	enrichAnalysis(res, text, "Mail/Belege/2026/11/26-B001-101679797-97767592.PDF")
	if res.Extracted["invoice_number"] != "97767592" {
		t.Fatalf("invoice_number=%q", res.Extracted["invoice_number"])
	}
	if res.Extracted["vendor"] != "Bundesanzeiger Verlag GmbH" {
		t.Fatalf("vendor=%q", res.Extracted["vendor"])
	}
	if res.Extracted["date"] != "2026-02-05" {
		t.Fatalf("date=%q", res.Extracted["date"])
	}
	if !strings.Contains(res.Title, "97767592") || !strings.Contains(res.Title, "Bundesanzeiger Verlag GmbH") {
		t.Fatalf("title=%q", res.Title)
	}
}

func TestEnrichHafvenInvoiceVendorAndGermanDate(t *testing.T) {
	text := `
Rechnung
Rechnungsnummer HAFVEN-28751
Ausstellungsdatum 6. Dezember 2026
Hafven GmbH & Co. KG                                 Rechnungsempfänger
2bconsult GmbH
Gesamtbetrag                                          199,00 €
`
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.8,
		Language:   "de",
		Extracted:  map[string]string{"invoice_number": "HAFVEN-28751"},
		Title:      "Invoice HAFVEN-28751",
	}
	enrichAnalysis(res, text, "Mail/Belege/2026/12/Invoice-HAFVEN-28751.pdf")
	if res.Extracted["vendor"] != "Hafven GmbH & Co. KG" {
		t.Fatalf("vendor=%q", res.Extracted["vendor"])
	}
	if res.Extracted["date"] != "2026-12-06" {
		t.Fatalf("date=%q", res.Extracted["date"])
	}
	if !strings.Contains(res.Title, "Hafven GmbH & Co. KG") {
		t.Fatalf("title=%q", res.Title)
	}
}

func TestEnrichEMLUsesSubjectAndFrom(t *testing.T) {
	text := `From: "Digitale Rechnung ETL" <digitale.rechnung@etl-hannover.de>
To: info@example.com
Date: 2026-11-06
Subject: Rechnung 12188 der ETL Treuhand Hannover vom 06.11.2026

anbei die Rechnung.
`
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.7,
		Language:   "de",
		Extracted:  map[string]string{},
		Title:      "2026 11 06 1235 digitale.rechnung etl hannover.de",
	}
	enrichAnalysis(res, text, "Mail/Belege/Mails/2026/11/2026-11-06_1235_digitale.rechnung_etl-hannover.de.eml")
	if res.DocType != "invoice" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Extracted["invoice_number"] != "12188" {
		t.Fatalf("invoice_number=%q", res.Extracted["invoice_number"])
	}
	if res.Extracted["vendor"] != "Digitale Rechnung ETL" {
		t.Fatalf("vendor=%q", res.Extracted["vendor"])
	}
	if res.Extracted["date"] != "2026-11-06" {
		t.Fatalf("date=%q", res.Extracted["date"])
	}
	if !strings.Contains(res.Title, "12188") || !strings.Contains(res.Title, "Digitale Rechnung ETL") {
		t.Fatalf("title=%q", res.Title)
	}
}

func TestEnrichInvoiceFields(t *testing.T) {
	text := `
Rechnung Nr. R-2024-0815
Muster GmbH
An: Beispiel AG
Datum: 15.03.2024
IBAN DE89 3704 0044 0532 0130 00
Gesamtbetrag EUR 1.234,56
`
	res := &storage.AnalysisResult{
		DocType:    "other",
		Confidence: 0.3,
		Extracted:  map[string]string{},
		Title:      "doc",
		Language:   "de",
	}
	enrichAnalysis(res, text, "rechnung.pdf")
	if res.DocType != "invoice" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Extracted["invoice_number"] != "R-2024-0815" {
		t.Fatalf("invoice_number=%q", res.Extracted["invoice_number"])
	}
	if res.Extracted["iban"] != "DE89370400440532013000" {
		t.Fatalf("iban=%q", res.Extracted["iban"])
	}
	if res.Extracted["amount"] != "1234.56" {
		t.Fatalf("amount=%q", res.Extracted["amount"])
	}
	if res.Extracted["date"] != "2024-03-15" {
		t.Fatalf("date=%q", res.Extracted["date"])
	}
	if res.Extracted["currency"] != "EUR" {
		t.Fatalf("currency=%q", res.Extracted["currency"])
	}
	if res.Confidence < 0.4 {
		t.Fatalf("confidence too low: %v", res.Confidence)
	}
}

func TestEnrichKeepsModelFields(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.9,
		Language:   "de",
		Extracted: map[string]string{
			"vendor":         "Acme",
			"invoice_number": "KEEP-1",
			"amount":         "10.00",
		},
	}
	enrichAnalysis(res, "Rechnung Nr. OTHER-9 Gesamtbetrag EUR 99,00", "x.pdf")
	if res.Extracted["invoice_number"] != "KEEP-1" {
		t.Fatalf("should keep model invoice_number, got %q", res.Extracted["invoice_number"])
	}
	if res.Extracted["amount"] != "10.00" {
		t.Fatalf("should keep model amount, got %q", res.Extracted["amount"])
	}
}

func TestNeedsClassifyRetry(t *testing.T) {
	if needsClassifyRetry(&storage.AnalysisResult{DocType: "other", Confidence: 0.9, Extracted: map[string]string{}}) {
		t.Fatal("confident other should not retry")
	}
	if !needsClassifyRetry(&storage.AnalysisResult{DocType: "other", Confidence: 0.3, Extracted: map[string]string{}}) {
		t.Fatal("unsure other should retry")
	}
	if !needsClassifyRetry(&storage.AnalysisResult{DocType: "invoice", Confidence: 0.2, Extracted: map[string]string{}}) {
		t.Fatal("low confidence should retry")
	}
	ok := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.8,
		Extracted:  map[string]string{"vendor": "Acme", "amount": "12"},
	}
	if needsClassifyRetry(ok) {
		t.Fatal("solid invoice should not retry")
	}
}

func TestPreferAnalysis(t *testing.T) {
	weak := &storage.AnalysisResult{DocType: "other", Confidence: 0.3}
	strong := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.7,
		Extracted:  map[string]string{"vendor": "A", "amount": "1"},
		Summary:    "ok",
	}
	got := preferAnalysis(weak, strong)
	if got != strong {
		t.Fatal("expected stronger result")
	}
}

func TestNormalizeAmountAndIBAN(t *testing.T) {
	if got := normalizeAmount("1.234,56"); got != "1234.56" {
		t.Fatalf("amount %q", got)
	}
	if got := normalizeAmount("17,493,00€"); got != "17493.00" {
		t.Fatalf("eu thousands amount %q", got)
	}
	if got := normalizeAmount("14994.00€"); got != "14994.00" {
		t.Fatalf("trailing euro %q", got)
	}
	if got := normalizeIBAN("de89 3704 0044 0532 0130 00"); got != "DE89370400440532013000" {
		t.Fatalf("iban %q", got)
	}
}

func TestEnrichStructuredTypAndSerial(t *testing.T) {
	text := `Dokument #0854
Ordner: invoices/2025
Typ: angebot
VendorRef: Hexa
Seriennummer: SN-10854

Freitext Zeile A.
`
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Confidence: 0.9,
		Language:   "de",
		Extracted: map[string]string{
			"vendor":         "Acme",
			"invoice_number": "#0854",
		},
	}
	enrichAnalysis(res, text, "bench/invoices/2025/doc-0854-angebot.txt")
	if res.DocType != "other" {
		t.Fatalf("doc_type=%q want other", res.DocType)
	}
	if res.Extracted["vendor"] != "Hexa" {
		t.Fatalf("vendor=%q", res.Extracted["vendor"])
	}
	if res.Extracted["invoice_number"] != "SN-10854" {
		t.Fatalf("invoice_number=%q", res.Extracted["invoice_number"])
	}
}

func TestEnrichRechnungFromTyp(t *testing.T) {
	text := `Typ: rechnung
VendorRef: LUDO
Seriennummer: SN-10782
`
	res := &storage.AnalysisResult{DocType: "other", Confidence: 0.4, Extracted: map[string]string{}, Language: "de"}
	enrichAnalysis(res, text, "doc-0782-rechnung.txt")
	if res.DocType != "invoice" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Extracted["vendor"] != "LUDO" || res.Extracted["invoice_number"] != "SN-10782" {
		t.Fatalf("extracted=%v", res.Extracted)
	}
}

func TestFilenameHintsRealWorld(t *testing.T) {
	cases := map[string]string{
		"echtdata/2bconsult/2bconsult/CV/CV_Bastian.pdf":                                                           "recruiting",
		"echtdata/2bconsult/Apple/2019-07-10 Rechnung Endrechnung iPad Pro.pdf":                                    "invoice",
		"echtdata/2bconsult/Apple/2017-02-28 Leasingvertrag MacBook2017.pdf":                                       "contract",
		"echtdata/2bconsult/Apple/2019-01-21 Angebot MacBook Restbetrag.pdf":                                       "other",
		"echtdata/2bconsult/ETL Treuhand/2018-03-05 Bescheid für 2016.pdf":                                         "tax",
		"echtdata/2bconsult/ETL Treuhand/2017-12-18 Rechnung 12470 Einkommensteuererklärung 2016.pdf":              "invoice",
		"echtdata/2bconsult/Stadtsparkasse/Kontoauszug/Konto_Auszug_2019.pdf":                                      "bank",
		"echtdata/2bconsult/Apple/2018-11-20 Kündigung Leasingvertrag.pdf":                                         "letter",
		"echtdata/2bconsult/Finanzamt/Steuernummern.odt":                                                           "tax",
		"echtdata/2bconsult/ETL Treuhand/Tipps/2017-06-06 Tipps und Wissenswertes Juni 2017.pdf":                   "other",
		"echtdata/2bconsult/ETL Treuhand/Tipps/Rundschreiben Mai.pdf":                                              "other",
		"echtdata/2bconsult/Exali/2016:2017/SEPA-Mandat_IT-Haftpflicht_43557.pdf":                                  "other",
		"echtdata/2bconsult/Exali/2017:2018/HP_Police_IT-Haftpflicht_43557.pdf":                                    "contract",
		"echtdata/2bconsult/Exali/2016:2017/HP_Antrag_IT-Haftpflicht_43557.pdf":                                    "contract",
		"echtdata/2bconsult/ElsterOnline/2016-11-21 Aktivierung Ihres Benutzerkontos beim ElsterOnline-Portal.pdf": "other",
		"echtdata/2bconsult/ETL Treuhand/2016-12-12 Vollmachten zur Vertretung in Steuersachen.pdf":                "letter",
		"echtdata/2bconsult/Stadtsparkasse Burgdorf/2018-04-25 Preisanpassung Girokonto.pdf":                       "letter",
		"echtdata/2bconsult/Exali/2016:2017/Mitteilung nach 19 VVG 18.2.2013.pdf":                                  "letter",
	}
	for path, want := range cases {
		if got := filenameTypeHint(path); got != want {
			t.Fatalf("%s: got %q want %q", path, got, want)
		}
	}
}

func TestEnrichTippsNotTax(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "tax", Confidence: 0.9, Language: "de",
		Title:     "Einkommensteuerbescheid 2016",
		Tags:      []string{"steuer", "finanzamt"},
		Extracted: map[string]string{},
	}
	path := "echtdata/2bconsult/ETL Treuhand/Tipps/2017-06-06 Tipps und Wissenswertes Juni 2017.pdf"
	enrichAnalysis(res, "ETL Treuhand\nTIPPS & WISSENSWERTES Für UNTERNEHMER\nFinanzamt Hinweise", path)
	if res.DocType != "other" {
		t.Fatalf("doc_type=%q want other", res.DocType)
	}
}

func TestEnrichInsuranceNotInvoiceOrRecruiting(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "invoice", Confidence: 0.95, Language: "de",
		Title:     "Rechnung EX.MPI.43557 – exali GmbH",
		Extracted: map[string]string{"invoice_number": "EX.MPI.43557", "vendor": "exali GmbH"},
	}
	path := "echtdata/2bconsult/Exali/2017:2018/HP_Police_IT-Haftpflicht_43557.pdf"
	enrichAnalysis(res, "Versicherungsschein\nIT-Haftpflicht\nNr. EX.MPI.43557", path)
	if res.DocType != "contract" {
		t.Fatalf("doc_type=%q want contract", res.DocType)
	}

	res2 := &storage.AnalysisResult{
		DocType: "recruiting", Confidence: 0.6, Language: "de",
		Title: "HP Antrag", Extracted: map[string]string{},
	}
	enrichAnalysis(res2, "Antrag IT-Haftpflicht", "echtdata/2bconsult/Exali/2016:2017/HP_Antrag_IT-Haftpflicht_43557.pdf")
	if res2.DocType != "contract" {
		t.Fatalf("doc_type=%q want contract", res2.DocType)
	}
}

func TestEnrichScrubsFalseKontoauszugTitle(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "bank", Confidence: 0.9, Language: "de",
		Title:     "Kontoauszug – Sparkasse Hannover",
		Tags:      []string{"bank", "kontoauszug"},
		Extracted: map[string]string{"iban": "DE53250501800000517321", "vendor": "Sparkasse Hannover"},
	}
	path := "echtdata/2bconsult/Gewerbe/2016-11-07 Auskunft aus dem Gewerberegister.pdf"
	enrichAnalysis(res, "Landeshauptstadt Hannover\nAuskunft aus dem Gewerberegister\nAngaben zum Betrieb", path)
	if res.DocType == "bank" {
		t.Fatalf("doc_type should not stay bank")
	}
	if looksLikeBankTitle(res.Title) {
		t.Fatalf("title still bank-like: %q", res.Title)
	}
}

func TestEnrichFilenameHintWithoutText(t *testing.T) {
	res := &storage.AnalysisResult{DocType: "invoice", Confidence: 0.9, Extracted: map[string]string{}, Language: "de"}
	enrichAnalysis(res, "", "echtdata/2bconsult/Stadtsparkasse/Kontoauszug/Konto_Auszug_2019.pdf")
	if res.DocType != "bank" {
		t.Fatalf("doc_type=%q want bank (filename hint without OCR text)", res.DocType)
	}
}

func TestDemoteStaleBankStatement(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "bank", Confidence: 0.85, Language: "de",
		Extracted: map[string]string{"iban": "DE16251513710100104579"},
	}
	enrichAnalysis(res, "SEPA-Lastschriftmandat\nIBAN DE16251513710100104579", "echtdata/2bconsult/Exali/SEPA-Mandat.pdf")
	if res.DocType != "other" {
		t.Fatalf("doc_type=%q want other (IBAN alone is not a bank statement)", res.DocType)
	}
}

func TestIsNonDocumentAsset(t *testing.T) {
	if !isNonDocumentAsset("echtdata/2bconsult/website/full/images/logo.png") {
		t.Fatal("website logo should skip")
	}
	if isNonDocumentAsset("echtdata/2bconsult/Apple/2019-07-10 Rechnung.pdf") {
		t.Fatal("invoice pdf must not skip")
	}
}

func TestRejectGarbageAmountAndDate(t *testing.T) {
	m := map[string]string{
		"amount": "BRUTTO", "date": "2016-01-00", "currency": "EUR",
		"iban": "PS880ZERTIFIZIERT", "invoice_number": "achzureichen.",
	}
	normalizeExtracted(m)
	if m["amount"] != "" || m["date"] != "" || m["iban"] != "" || m["invoice_number"] != "" {
		t.Fatalf("got %#v", m)
	}
	m2 := map[string]string{"amount": "10/2016"}
	normalizeExtracted(m2)
	if m2["amount"] != "" {
		t.Fatalf("date-like amount kept: %#v", m2)
	}
}
