package skald

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCreateStornoNumberSuffix(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{Enabled: true, OutputDir: "Ausgangsrechnungen"}, filepath.Join(root, ".heimdall"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.SaveSeller(Seller{
		Name: "Nordlicht GmbH", Street: "Demostr. 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE123456789", IBAN: "DE02120300000000202051",
		Email: "billing@nordlicht.example", DefaultCurrency: "EUR", DefaultTaxRate: "19", PaymentMeansCode: "30",
	})
	cust, err := svc.UpsertCustomer(Customer{
		Name: "Client Corp AG", Street: "Kundenweg 2", PostalCode: "80331", City: "München",
		CountryCode: "DE", Email: "ap@client.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.CreateInvoice(cust.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.Lines = []Line{{
		Description: "Beratung", Quantity: "2", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv.IssueDate = time.Now().UTC().Format("2006-01-02")
	inv.DeliveryDate = inv.IssueDate
	inv.DueDate = inv.IssueDate
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	approved, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}

	storno, err := svc.CreateStorno(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := approved.Number + "-S"
	if storno.Number != want {
		t.Fatalf("storno number got %q want %q", storno.Number, want)
	}
	if storno.Kind != "Storno" || storno.CreditOf != approved.ID {
		t.Fatalf("storno meta: %+v", storno)
	}
	if !storno.Immutable || storno.Status != StatusApproved {
		t.Fatalf("storno status: %+v", storno)
	}
	orig, err := svc.GetInvoice(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if orig.Status != StatusCancelled {
		t.Fatalf("original should be cancelled, got %s", orig.Status)
	}
	// Idempotent second call returns existing storno.
	again, err := svc.CreateStorno(approved.ID)
	if err == nil {
		t.Fatal("expected error cancelling already-cancelled invoice")
	}
	_ = again
}
