package skald

import (
	"path/filepath"
	"testing"
)

func TestCreateInvoicePaymentTermsResolution(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{Enabled: true, OutputDir: "Ausgangsrechnungen"}, filepath.Join(root, ".heimdall"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SaveSeller(Seller{
		Name: "Nordlicht GmbH", Street: "Demostr. 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE123456789", IBAN: "DE02120300000000202051",
		Email: "billing@nordlicht.example", DefaultCurrency: "EUR", DefaultTaxRate: "19", PaymentMeansCode: "30",
	}); err != nil {
		t.Fatal(err)
	}
	plain, err := svc.UpsertCustomer(Customer{
		Name: "Plain AG", Street: "Kundenweg 2", PostalCode: "80331", City: "München",
		CountryCode: "DE", Email: "ap@plain.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.CreateInvoice(plain.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if inv.PaymentTermsDays != DefaultPaymentTermsDays {
		t.Fatalf("default terms = %d, want %d", inv.PaymentTermsDays, DefaultPaymentTermsDays)
	}
	if inv.DueDate != dueDateFromIssue(inv.IssueDate, DefaultPaymentTermsDays) {
		t.Fatalf("default due = %q", inv.DueDate)
	}

	cust, err := svc.UpsertCustomer(Customer{
		Name: "Terms AG", Street: "Kundenweg 3", PostalCode: "80331", City: "München",
		CountryCode: "DE", Email: "ap@terms.example", PaymentTermsDays: 14,
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err = svc.CreateInvoice(cust.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if inv.PaymentTermsDays != 14 {
		t.Fatalf("customer terms = %d, want 14", inv.PaymentTermsDays)
	}

	art, err := svc.UpsertArticle(Article{Description: "Beratung", Unit: "HUR", UnitPrice: "100", TaxRate: "19"})
	if err != nil {
		t.Fatal(err)
	}
	proj, err := svc.UpsertProject(Project{
		Name: "Website", CustomerID: cust.ID, ArticleIDs: []string{art.ID}, PaymentTermsDays: 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err = svc.CreateInvoice(cust.ID, proj.ID)
	if err != nil {
		t.Fatal(err)
	}
	if inv.PaymentTermsDays != 30 {
		t.Fatalf("project terms = %d, want 30", inv.PaymentTermsDays)
	}
	if inv.DueDate != dueDateFromIssue(inv.IssueDate, 30) {
		t.Fatalf("project due = %q", inv.DueDate)
	}
}
