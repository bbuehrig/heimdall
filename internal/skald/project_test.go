package skald

import "testing"

func TestComputeProjectBudget(t *testing.T) {
	p := Project{
		ID: "p1", Name: "Website", CustomerID: "c1",
		ArticleIDs: []string{"a1"}, BudgetQty: "40", BudgetUnit: "HUR",
	}
	arts := []Article{{ID: "a1", Description: "Entwicklung", Unit: "HUR"}}
	invoices := []Invoice{
		{ID: "i1", ProjectID: "p1", Status: StatusApproved, Lines: []Line{
			{Quantity: "10", Unit: "HUR"},
			{Quantity: "2", Unit: "C62"}, // ignored (wrong unit)
		}},
		{ID: "i2", ProjectID: "p1", Status: StatusDraft, Lines: []Line{
			{Quantity: "99", Unit: "HUR"}, // ignored (draft)
		}},
		{ID: "i3", ProjectID: "p1", Status: StatusPaid, Lines: []Line{
			{Quantity: "5.5", Unit: "h"},
		}},
	}
	b := ComputeProjectBudget(p, invoices, arts, "Acme")
	if b.UsedQty != "15.50" {
		t.Fatalf("used=%s want 15.50", b.UsedQty)
	}
	if b.RemainingQty != "24.50" {
		t.Fatalf("remaining=%s want 24.50", b.RemainingQty)
	}
	if b.InvoiceCount != 2 {
		t.Fatalf("invoice_count=%d", b.InvoiceCount)
	}
	if b.UsedPct < 38 || b.UsedPct > 39 {
		t.Fatalf("used_pct=%v", b.UsedPct)
	}
}

func TestNormalizeUnit(t *testing.T) {
	cases := map[string]string{"h": "HUR", "Stk": "C62", "Tag": "DAY", "km": "KTM", "Monat": "MON"}
	for in, want := range cases {
		if got := NormalizeUnit(in); got != want {
			t.Fatalf("%q → %q want %q", in, got, want)
		}
	}
}
