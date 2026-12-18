package skald

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dunningTestService(t *testing.T) (*Service, string, string) {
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
	return svc, root, cust.ID
}

func approveOverdueInvoice(t *testing.T, svc *Service, customerID string, due time.Time) Invoice {
	t.Helper()
	inv, err := svc.CreateInvoice(customerID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.Lines = []Line{{
		Description: "Beratung", Quantity: "1", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv.IssueDate = due.AddDate(0, 0, -14).Format("2006-01-02")
	inv.DeliveryDate = inv.IssueDate
	inv.DueDate = due.Format("2006-01-02")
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

func TestDunningSequenceWritesPDFsWithoutTouchingInvoiceFiles(t *testing.T) {
	svc, root, custID := dunningTestService(t)
	inv := approveOverdueInvoice(t, svc, custID, time.Now().AddDate(0, 0, -2))
	pdfAbs := filepath.Join(root, filepath.FromSlash(inv.Artifacts.PDF))
	xmlAbs := filepath.Join(root, filepath.FromSlash(inv.Artifacts.XML))
	pdfBefore, err := os.ReadFile(pdfAbs)
	if err != nil {
		t.Fatal(err)
	}
	xmlBefore, err := os.ReadFile(xmlAbs)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateDunning(inv.ID, DunningFirst); err == nil {
		t.Fatal("expected first dunning to require payment reminder")
	}

	out, err := svc.CreateDunning(inv.ID, DunningReminder)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Dunning) != 1 || out.Dunning[0].Stage != DunningReminder {
		t.Fatalf("dunning=%+v", out.Dunning)
	}
	if out.ReminderDate == "" {
		t.Fatal("expected reminder_date")
	}
	noticePDF := filepath.Join(root, filepath.FromSlash(out.Dunning[0].PDF))
	raw, err := os.ReadFile(noticePDF)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 200 || !strings.HasPrefix(string(raw), "%PDF") {
		t.Fatalf("dunning pdf invalid size=%d", len(raw))
	}
	if !strings.Contains(out.Dunning[0].PDF, "Zahlungserinnerung_") {
		t.Fatalf("filename %s", out.Dunning[0].PDF)
	}
	assertPDFContains(t, noticePDF, "Zahlungserinnerung", out.Number, "Client Corp AG", "Offener Betrag")

	if _, err := svc.CreateDunning(inv.ID, DunningReminder); err == nil {
		t.Fatal("expected duplicate reminder to fail")
	}
	out, err = svc.CreateDunning(inv.ID, DunningFirst)
	if err != nil {
		t.Fatal(err)
	}
	out, err = svc.CreateDunning(inv.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Dunning) != 3 || out.Dunning[2].Stage != DunningSecond {
		t.Fatalf("stages=%+v", out.Dunning)
	}
	if _, err := svc.CreateDunning(inv.ID, DunningSecond); err == nil {
		t.Fatal("expected fourth notice to fail")
	}

	pdfAfter, _ := os.ReadFile(pdfAbs)
	xmlAfter, _ := os.ReadFile(xmlAbs)
	if string(pdfAfter) != string(pdfBefore) || string(xmlAfter) != string(xmlBefore) {
		t.Fatal("frozen invoice artifacts changed")
	}
	path, err := svc.OpenDunningPDF(inv.ID, DunningFirst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestDunningRejectedWhenNotOverdueOrPaid(t *testing.T) {
	svc, _, custID := dunningTestService(t)
	future := approveOverdueInvoice(t, svc, custID, time.Now().AddDate(0, 0, 10))
	if InvoiceIsOverdue(future, time.Now()) {
		t.Fatal("future due date must not be overdue")
	}
	if _, err := svc.CreateDunning(future.ID, DunningReminder); err == nil {
		t.Fatal("expected not-overdue invoice to be rejected")
	}

	overdue := approveOverdueInvoice(t, svc, custID, time.Now().AddDate(0, 0, -1))
	if _, err := svc.RecordPayment(overdue.ID, overdue.Totals.Gross, time.Now().Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateDunning(overdue.ID, DunningReminder); err == nil {
		t.Fatal("expected paid invoice to be rejected")
	}
}

func TestDunningPartialPaymentShowsOpenAmount(t *testing.T) {
	svc, root, custID := dunningTestService(t)
	inv := approveOverdueInvoice(t, svc, custID, time.Now().AddDate(0, 0, -3))
	if _, err := svc.RecordPayment(inv.ID, "19.00", time.Now().Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	out, err := svc.CreateDunning(inv.ID, DunningReminder)
	if err != nil {
		t.Fatal(err)
	}
	open, err := InvoiceOpenAmount(out)
	if err != nil {
		t.Fatal(err)
	}
	if open.StringFixed(2) != "100.00" {
		t.Fatalf("open=%s want 100.00", open.StringFixed(2))
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(out.Dunning[0].PDF)))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 200 {
		t.Fatal("short pdf")
	}
	assertPDFContains(t, filepath.Join(root, filepath.FromSlash(out.Dunning[0].PDF)), "100,00", "Bereits bezahlt")
}

func assertPDFContains(t *testing.T, path string, wants ...string) {
	t.Helper()
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not installed")
	}
	out, err := exec.Command(bin, "-layout", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Fatalf("pdf missing %q\n%s", want, text)
		}
	}
}
