package skald

import (
	"path/filepath"
	"testing"
	"time"
)

func replacementTestService(t *testing.T) (*Service, string) {
	t.Helper()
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
	cust, err := svc.UpsertCustomer(Customer{
		Name: "Client Corp AG", Street: "Kundenweg 2", PostalCode: "80331", City: "München",
		CountryCode: "DE", Email: "ap@client.example", PaymentTermsDays: 14,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc, cust.ID
}

func approveSimpleInvoice(t *testing.T, svc *Service, customerID string) Invoice {
	t.Helper()
	inv, err := svc.CreateInvoice(customerID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.Lines = []Line{{
		Description: "Beratung", Quantity: "2", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv.IssueDate = time.Now().UTC().Format("2006-01-02")
	inv.DeliveryDate = inv.IssueDate
	inv.Subject = "Website"
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReplacementRootNumber(t *testing.T) {
	cases := map[string]string{
		"R-2026-0001":   "R-2026-0001",
		"R-2026-0001-2": "R-2026-0001",
		"R-2026-0001-3": "R-2026-0001",
		"000199":        "000199",
		"000199-2":      "000199",
		"R-2026-0001-S": "R-2026-0001",
	}
	for in, want := range cases {
		if got := replacementRootNumber(in); got != want {
			t.Fatalf("%s: got %s want %s", in, got, want)
		}
	}
}

func TestCreateReplacementAfterStorno(t *testing.T) {
	svc, custID := replacementTestService(t)
	approved := approveSimpleInvoice(t, svc, custID)
	if _, err := svc.CreateReplacement(approved.ID); err == nil {
		t.Fatal("expected replacement before storno to fail")
	}
	if _, err := svc.CreateStorno(approved.ID); err != nil {
		t.Fatal(err)
	}

	draft, err := svc.CreateReplacement(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Status != StatusDraft || draft.Replaces != approved.ID || draft.Number != "" {
		t.Fatalf("draft=%+v", draft)
	}
	if draft.Subject != "Website" || len(draft.Lines) != 1 || draft.Lines[0].Quantity != "2" {
		t.Fatalf("copied lines/subject: %+v", draft)
	}
	again, err := svc.CreateReplacement(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != draft.ID {
		t.Fatal("expected existing replacement draft")
	}

	draft.Subject = "Website korrigiert"
	draft, err = svc.UpdateInvoice(draft)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Replaces != approved.ID {
		t.Fatal("update dropped replaces")
	}

	replaced, err := svc.Approve(draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := approved.Number + "-2"
	if replaced.Number != want {
		t.Fatalf("number got %q want %q", replaced.Number, want)
	}
	if replaced.Status != StatusApproved || !replaced.Immutable {
		t.Fatalf("approved replacement: %+v", replaced)
	}
	if replaced.Artifacts.PDF == "" || replaced.Artifacts.XML == "" {
		t.Fatal("missing replacement artifacts")
	}

	opened, err := svc.CreateReplacement(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if opened.ID != replaced.ID {
		t.Fatal("expected active replacement to be returned")
	}

	if _, err := svc.CreateStorno(replaced.ID); err != nil {
		t.Fatal(err)
	}
	fromCancelledReplacement, err := svc.CreateReplacement(replaced.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fromCancelledReplacement.Replaces != approved.ID || fromCancelledReplacement.Status != StatusDraft {
		t.Fatalf("replacement of cancelled -2 should attach to original: %+v", fromCancelledReplacement)
	}
	next, err := svc.CreateReplacement(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != fromCancelledReplacement.ID {
		t.Fatal("expected the same open replacement draft")
	}
	next, err = svc.Approve(next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if next.Number != approved.Number+"-3" {
		t.Fatalf("second replacement number %q", next.Number)
	}
}

func TestApproveDoesNotConsumeSeriesForReplacement(t *testing.T) {
	svc, custID := replacementTestService(t)
	first := approveSimpleInvoice(t, svc, custID)
	if _, err := svc.CreateStorno(first.ID); err != nil {
		t.Fatal(err)
	}
	draft, err := svc.CreateReplacement(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Approve(draft.ID); err != nil {
		t.Fatal(err)
	}
	second := approveSimpleInvoice(t, svc, custID)
	if second.Number == first.Number+"-2" {
		t.Fatal("series reused replacement number")
	}
	if second.Number == first.Number {
		t.Fatal("series number did not advance")
	}
}
