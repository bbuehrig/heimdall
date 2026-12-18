package skald

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSendEmailRequiresSMTPAndRecipientFallback(t *testing.T) {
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
		CountryCode: "DE", Email: "ap@client.example", ContactEmail: "buchhaltung@client.example",
		InvoiceEmail: "rechnung@client.example",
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
	inv.SendEmail = boolPtr(true)
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SendEmail(inv.ID, MailSend{}); err == nil || !strings.Contains(err.Error(), "approve") {
		t.Fatalf("draft send: %v", err)
	}
	approved, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := svc.invoiceRecipientEmail(approved, ""); got != "rechnung@client.example" {
		t.Fatalf("recipient = %q, want invoice email", got)
	}
	if got := svc.invoiceRecipientEmail(approved, "other@example.test"); got != "other@example.test" {
		t.Fatalf("explicit recipient = %q", got)
	}
	if err := svc.SendEmail(approved.ID, MailSend{}); err == nil || !strings.Contains(err.Error(), "SMTP not configured") {
		t.Fatalf("smtp missing: %v", err)
	}
}

func TestComposeInvoiceMailExpandsCustomerTemplate(t *testing.T) {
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
		CountryCode: "DE", Email: "ap@client.example",
		InvoiceEmail:       "rechnung@client.example",
		InvoiceMailSubject: "Rechnung {{invoice_number}} für {{period}}",
		InvoiceMailBody:    "Hallo {{customer_name}}, anbei die Rechnung für {{period}} über {{gross}} {{currency}}.",
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.CreateInvoice(cust.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.IssueDate = "2026-10-15"
	inv.PeriodStart = "2026-10-01"
	inv.PeriodEnd = "2026-10-31"
	inv.SendEmail = boolPtr(true)
	inv.Lines = []Line{{
		Description: "Beratung Oktober", Quantity: "1", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	approved, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	mail, err := svc.ComposeInvoiceMail(approved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if mail.To != "rechnung@client.example" {
		t.Fatalf("to = %q", mail.To)
	}
	wantSubject := "Rechnung " + approved.Number + " für Oktober 2026"
	if mail.Subject != wantSubject {
		t.Fatalf("subject = %q, want %q", mail.Subject, wantSubject)
	}
	if !strings.Contains(mail.Body, "Hallo Client Corp AG") || !strings.Contains(mail.Body, "Oktober 2026") || !strings.Contains(mail.Body, "119,00 EUR") {
		t.Fatalf("body = %q", mail.Body)
	}
	if len(mail.Attachments) < 2 || mail.Attachments[0].Kind != "pdf" || mail.Attachments[1].Kind != "xml" {
		t.Fatalf("attachments = %#v", mail.Attachments)
	}
}

func TestSendEmailRequiresInvoiceFlag(t *testing.T) {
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
		Description: "Beratung", Quantity: "1", Unit: "HUR", UnitPrice: "100.00",
		TaxRate: "19", TaxCategory: "S",
	}}
	inv, err = svc.UpdateInvoice(inv)
	if err != nil {
		t.Fatal(err)
	}
	approved, err := svc.Approve(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ComposeInvoiceMail(approved.ID); err == nil || !strings.Contains(err.Error(), "not marked") {
		t.Fatalf("compose without flag: %v", err)
	}
	if err := svc.SendEmail(approved.ID, MailSend{To: "ap@client.example"}); err == nil || !strings.Contains(err.Error(), "not marked") {
		t.Fatalf("send without flag: %v", err)
	}
}

func TestNormalizeSMTPIdentityUsesUserWhenFromIsDisplayName(t *testing.T) {
	name, addr := NormalizeSMTPIdentity("HEIMDALL - 2bconsult.eu", "", "no-reply@2bconsult.eu")
	if name != "HEIMDALL - 2bconsult.eu" || addr != "no-reply@2bconsult.eu" {
		t.Fatalf("name=%q addr=%q", name, addr)
	}
	got := FormatMailbox(name, addr)
	if got != `"HEIMDALL - 2bconsult.eu" <no-reply@2bconsult.eu>` {
		t.Fatalf("mailbox = %q", got)
	}
}

func TestBuildMIMEIncludesPDFAndXML(t *testing.T) {
	msg := string(buildMIME("from@example.test", "to@example.test", "Rechnung R-1 für März", "Hallo", "R-1", []byte("%PDF"), []byte("<xml/>")))
	for _, want := range []string{"Subject: =?UTF-8?B?", "filename=\"R-1.pdf\"", "filename=\"R-1.xml\"", "multipart/mixed"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("mime missing %q in %s", want, msg)
		}
	}
}
