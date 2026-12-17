package skald

import "testing"

func TestComputeTotals(t *testing.T) {
	tot, err := ComputeTotals([]Line{
		{Description: "A", Quantity: "2", Unit: "C62", UnitPrice: "100.00", TaxRate: "19", TaxCategory: "S"},
		{Description: "B", Quantity: "1", Unit: "C62", UnitPrice: "50.00", DiscountPct: "10", TaxRate: "19", TaxCategory: "S"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// 200 + 45 = 245 net; tax 19% = 46.55; gross 291.55
	if tot.Net != "245.00" {
		t.Fatalf("net=%s", tot.Net)
	}
	if tot.Tax != "46.55" {
		t.Fatalf("tax=%s", tot.Tax)
	}
	if tot.Gross != "291.55" {
		t.Fatalf("gross=%s", tot.Gross)
	}
}

func TestFormatNumber(t *testing.T) {
	s := Series{Prefix: "RE", Pattern: "{prefix}-{yyyy}-{####}", NextNumber: 7}
	got := formatNumber(s, 2026, 7)
	if got != "RE-2026-0007" {
		t.Fatalf("got %s", got)
	}
	// Prefix from settings applies even when the pattern is number-only.
	s2 := Series{Prefix: "R", Pattern: "{#####}", NextNumber: 100}
	got2 := formatNumber(s2, 2026, 100)
	if got2 != "R-00100" {
		t.Fatalf("number-only pattern got %s want R-00100", got2)
	}
}

func TestInvoiceArtifactNaming(t *testing.T) {
	inv := Invoice{
		Number:    "R-00100",
		IssueDate: "2026-03-15",
		CustomerSnap: &Customer{Name: "Acme GmbH"},
	}
	base := invoiceArtifactBaseName(inv)
	wantBase := "Rechnung_R-00100_Acme_GmbH_2026-03-15"
	if base != wantBase {
		t.Fatalf("base=%q want %q", base, wantBase)
	}
	title := invoiceDocumentTitle(inv)
	wantTitle := "Rechnung R-00100 Acme GmbH 2026-03-15"
	if title != wantTitle {
		t.Fatalf("title=%q want %q", title, wantTitle)
	}
}
