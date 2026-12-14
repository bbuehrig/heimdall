package huginn

import (
	"strings"
	"testing"

	"heimdall/internal/storage"
)

func TestRefineKontoauszugTitle(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType:    "invoice",
		Title:      "Rechnung 20200930-NI018-00001400509 – Stadtsparkasse Burgdorf an Bastian Bührig",
		Language:   "de",
		Extracted:  map[string]string{"invoice_number": "20200930-NI018-00001400509", "vendor": "Stadtsparkasse Burgdorf"},
		Confidence: 1,
	}
	text := "Kontoauszug 9/2020\nGeschäftsgirokonto 100104579"
	path := "echtdata/2bconsult/Stadtsparkasse Burgdorf/Kontoauszug/Konto_100104579-Auszug_2020_009.PDF"
	enrichAnalysis(res, text, path)
	if res.DocType != "bank" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Title != "Kontoauszug 9/2020 – Stadtsparkasse Burgdorf" {
		t.Fatalf("title=%q", res.Title)
	}
	if res.Extracted["invoice_number"] != "" {
		t.Fatalf("invoice_number should be cleared, got %q", res.Extracted["invoice_number"])
	}
	if !containsTag(res.Tags, "kontoauszug") {
		t.Fatalf("tags=%v", res.Tags)
	}
}

func TestRefineGewerbeanmeldung(t *testing.T) {
	res := &storage.AnalysisResult{DocType: "contract", Title: "Contract", Language: "de", Extracted: map[string]string{}}
	path := "echtdata/2bconsult/Gewerbe/alt/2004-02-16 mediatankstelle Gewerbe-Ab-Anmeldung.pdf"
	enrichAnalysis(res, "Gewerbeanmeldung Formular", path)
	if res.DocType != "other" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if !strings.Contains(res.Title, "Gewerbeanmeldung") {
		t.Fatalf("title=%q", res.Title)
	}
	if !strings.Contains(strings.ToLower(res.Title), "mediatankstelle") {
		t.Fatalf("title should keep business name, got %q", res.Title)
	}
}

func TestRefineQuittungGewerbe(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "receipt", Title: "Receipt", Language: "de",
		Extracted: map[string]string{"amount": "25.00"},
	}
	text := "Landeshauptstadt Hannover\nQUITTUNG Nr.: 2018/Re/GÜW/025523\nVerwaltungsgebühr für Gewerbeabmeldung"
	path := "echtdata/2bconsult/Gewerbe/2018-02-06 Quittung Gewerbeabmeldung.pdf"
	enrichAnalysis(res, text, path)
	if res.DocType != "receipt" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if !strings.Contains(res.Title, "Quittung") || !strings.Contains(res.Title, "Hannover") {
		t.Fatalf("title=%q", res.Title)
	}
}

func TestRefineLetterSubject(t *testing.T) {
	res := &storage.AnalysisResult{DocType: "letter", Title: "Letter", Language: "de", Extracted: map[string]string{}}
	text := "Thema: Unternehmer-Steuernummer und Umsatzsteuer-IdentifikationsnummerSehr geehrte Damen und Herrenhiermit"
	path := "echtdata/2bconsult/Finanzamt/Steuernummern.odt"
	enrichAnalysis(res, text, path)
	if res.DocType != "tax" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Title != "Unternehmer-Steuernummer und Umsatzsteuer-Identifikationsnummer" {
		t.Fatalf("title=%q", res.Title)
	}
}

func TestTaxDoesNotOverrideAccountantInvoice(t *testing.T) {
	res := &storage.AnalysisResult{DocType: "other", Title: "Doc", Language: "de", Extracted: map[string]string{}}
	path := "echtdata/2bconsult/ETL Treuhand/2017-12-18 Rechnung 12470 Einkommensteuererklärung 2016.pdf"
	enrichAnalysis(res, "Rechnung Nr. 12470", path)
	if res.DocType != "invoice" {
		t.Fatalf("doc_type=%q want invoice (accountant bill, not tax filing)", res.DocType)
	}
}

func TestRefineKandidatendeckblatt(t *testing.T) {
	res := &storage.AnalysisResult{
		DocType: "other", Title: "Kandidatendeckblatt", Language: "de",
		Extracted: map[string]string{"customer": "Bastian Bührig"},
		Tags:      []string{"job"},
	}
	path := "echtdata/2bconsult/2bconsult/CV/AXTERA_Kandidatendeckblatt.docx"
	enrichAnalysis(res, "Name, Vorname Bastian Bührig", path)
	if res.DocType != "recruiting" {
		t.Fatalf("doc_type=%q", res.DocType)
	}
	if res.Title != "Kandidatendeckblatt – Bastian Bührig" {
		t.Fatalf("title=%q", res.Title)
	}
	if !containsTag(res.Tags, "recruiting") {
		t.Fatalf("tags=%v", res.Tags)
	}
}

func containsTag(tags []string, want string) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}
