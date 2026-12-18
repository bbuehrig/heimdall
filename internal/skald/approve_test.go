package skald

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestApproveWritesPDFAAndXML(t *testing.T) {
	root := t.TempDir()
	meta := filepath.Join(root, ".heimdall")
	watch := root
	svc, err := New(Config{Enabled: true, OutputDir: "Ausgangsrechnungen"}, meta, watch, nil)
	if err != nil {
		t.Fatal(err)
	}
	seller := Seller{
		Name: "Nordlicht GmbH", Street: "Demostr. 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE123456789", IBAN: "DE02120300000000202051",
		Email: "billing@nordlicht.example", Phone: "+49 511 0000", ContactName: "Buchhaltung",
		DefaultCurrency: "EUR", DefaultTaxRate: "19", PaymentMeansCode: "30",
	}
	if err := svc.SaveSeller(seller); err != nil {
		t.Fatal(err)
	}
	cust, err := svc.UpsertCustomer(Customer{
		Name: "Client Corp AG", Street: "Kundenweg 2", PostalCode: "80331", City: "München",
		CountryCode: "DE", VATID: "DE987654321", Email: "ap@client.example",
		BuyerReference: "LR-DEMO-1", PaymentTermsDays: 14,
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
	inv.DueDate = time.Now().UTC().AddDate(0, 0, 14).Format("2006-01-02")
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if out.Number == "" || out.Status != StatusApproved || !out.Immutable {
		t.Fatalf("bad approve: %+v", out)
	}
	if out.Artifacts.PDF == "" || out.Artifacts.XML == "" {
		t.Fatalf("missing artifacts: %+v", out.Artifacts)
	}
	pdf := filepath.Join(watch, filepath.FromSlash(out.Artifacts.PDF))
	xml := filepath.Join(watch, filepath.FromSlash(out.Artifacts.XML))
	if st, err := os.Stat(pdf); err != nil || st.Size() < 100 {
		t.Fatalf("pdf: %v size=%v", err, st)
	}
	if st, err := os.Stat(xml); err != nil || st.Size() < 100 {
		t.Fatalf("xml: %v size=%v", err, st)
	}
	raw, _ := os.ReadFile(xml)
	if !containsBytes(raw, []byte("CrossIndustryInvoice")) && !containsBytes(raw, []byte("rsm:")) {
		// CII root may vary; ensure non-empty XML-ish
		if raw[0] != '<' {
			t.Fatalf("xml not XML: %q", string(raw[:min(80, len(raw))]))
		}
	}

	if _, err := svc.UpdateInvoice(out); err == nil {
		t.Fatal("expected UpdateInvoice to fail on approved invoice")
	}
	out.Subject = "tampered"
	if _, err := svc.UpdateInvoice(out); err == nil {
		t.Fatal("expected UpdateInvoice to reject content changes")
	}
	if err := svc.DeleteInvoice(out.ID); err == nil {
		t.Fatal("expected DeleteInvoice to fail on approved invoice")
	}
	if _, err := svc.PreviewPDF(out.ID, &Invoice{Subject: "hack", Lines: out.Lines}); err == nil {
		t.Fatal("expected PreviewPDF override to fail on immutable invoice")
	}
	frozen, err := svc.PreviewPDF(out.ID, nil)
	if err != nil || len(frozen) < 100 {
		t.Fatalf("frozen preview: err=%v len=%d", err, len(frozen))
	}
	onDisk, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if string(frozen) != string(onDisk) {
		t.Fatal("preview must return frozen on-disk PDF bytes")
	}
	if st, err := os.Stat(pdf); err != nil || st.Mode().Perm()&0o222 != 0 {
		t.Fatalf("pdf should be read-only, mode=%v err=%v", st.Mode(), err)
	}
}

func TestApproveFillsMissingDueDate(t *testing.T) {
	root := t.TempDir()
	meta := filepath.Join(root, ".heimdall")
	svc, err := New(Config{Enabled: true, OutputDir: "Ausgangsrechnungen"}, meta, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	seller := Seller{
		Name: "Nordlicht GmbH", Street: "Demostr. 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE123456789", IBAN: "DE02120300000000202051",
		Email: "billing@nordlicht.example", Phone: "+49 511 0000", ContactName: "Buchhaltung",
		DefaultCurrency: "EUR", DefaultTaxRate: "19", PaymentMeansCode: "30",
	}
	if err := svc.SaveSeller(seller); err != nil {
		t.Fatal(err)
	}
	cust, err := svc.UpsertCustomer(Customer{
		Name: "Client Corp AG", Street: "Kundenweg 2", PostalCode: "80331", City: "München",
		CountryCode: "DE", VATID: "DE987654321", Email: "ap@client.example",
		BuyerReference: "LR-DEMO-1", PaymentTermsDays: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.CreateInvoice(cust.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.Lines = []Line{{
		Description: "Beratung", Quantity: "1", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv.IssueDate = "2026-12-01"
	inv.DeliveryDate = inv.IssueDate
	inv.DueDate = ""
	inv.PaymentTermsDays = 0
	if err := svc.store.SaveInvoice(inv); err != nil {
		t.Fatal(err)
	}
	out, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if out.PaymentTermsDays != 10 {
		t.Fatalf("payment_terms_days = %d, want 10", out.PaymentTermsDays)
	}
	if out.DueDate != "2026-12-11" {
		t.Fatalf("due_date = %q, want 2026-12-11 from payment terms", out.DueDate)
	}
}

func containsBytes(b, sub []byte) bool {
	return len(sub) == 0 || (len(b) >= len(sub) && stringIndex(b, sub) >= 0)
}

func stringIndex(b, sub []byte) int {
	outer := string(b)
	inner := string(sub)
	for i := 0; i+len(inner) <= len(outer); i++ {
		if outer[i:i+len(inner)] == inner {
			return i
		}
	}
	return -1
}
