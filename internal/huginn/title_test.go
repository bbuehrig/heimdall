package huginn

import "testing"

func TestTitleFromFilename(t *testing.T) {
	got := titleFromFilename("test/Stromnetzbetreiber_20230725.xlsx")
	if got != "Stromnetzbetreiber 20230725" {
		t.Fatalf("got %q", got)
	}
	if !isGenericTitle("Dokument") || isGenericTitle("Rechnung 1") {
		t.Fatal("generic title helper mismatch")
	}
}

func TestCanonicalizeInvoiceTitle(t *testing.T) {
	got := canonicalizeTitle("invoice", "de", "whatever", map[string]string{
		"invoice_number": "R-00196",
		"vendor":         "2bconsult GmbH",
		"customer":       "LUDO Solutions GmbH",
	})
	want := "Rechnung R-00196 – 2bconsult GmbH an LUDO Solutions GmbH"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	got2 := canonicalizeTitle("invoice", "de", "Rechnung R-00198 LUDO Solutions GmbH 2026-11-30", map[string]string{
		"invoice_number": "R-00198",
		"vendor":         "2bconsult GmbH",
		"customer":       "LUDO Solutions GmbH",
	})
	want2 := "Rechnung R-00198 – 2bconsult GmbH an LUDO Solutions GmbH"
	if got2 != want2 {
		t.Fatalf("got %q want %q", got2, want2)
	}
}
