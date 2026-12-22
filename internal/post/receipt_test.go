package post

import (
	"context"
	"strings"
	"testing"
)

func TestStripStyleBlocksRemovesCSS(t *testing.T) {
	got := stripStyleBlocks(`<style>.x{color:red}</style><p>Zahlungsbeleg 12,00 € für Straße</p>`)
	if strings.Contains(got, "color:red") || !strings.Contains(got, "Zahlungsbeleg") {
		t.Fatalf("cleaned=%q", got)
	}
}

func TestReceiptCandidateIgnoresSignatureAndIntermediary(t *testing.T) {
	svc := &Service{}
	sig := Message{
		Subject:     "Frage zum WordPress-Update",
		Attachments: []Attachment{{Filename: "Signatur allgemein.jpg", ContentType: "image/jpeg", Data: []byte("img")}},
	}
	if svc.isReceiptCandidate(sig) {
		t.Fatal("signature image must not be a receipt")
	}
	lead := Message{
		Subject:     "Projektanfrage Teamative: Golang Entwickler (m/w/d)",
		Text:        "Wir suchen einen Freelancer.",
		Attachments: []Attachment{{Filename: "image001.png", ContentType: "image/png", Data: []byte("img")}},
	}
	if svc.isReceiptCandidate(lead) {
		t.Fatal("intermediary mail must not be a receipt")
	}
	profile := Message{
		Subject:     "Java-Unterstützung für Ihre Kundenprojekte",
		Attachments: []Attachment{{Filename: "Marcus-Biel-Profil-2026-Deutsch.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if svc.isReceiptCandidate(profile) {
		t.Fatal("profile pdf must not be a receipt")
	}
	holder := Message{
		Subject:     "Haltererklärung // MG 4 Urban",
		Attachments: []Attachment{{Filename: "Haltererklärung.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if svc.isReceiptCandidate(holder) {
		t.Fatal("holder declaration must not be a receipt")
	}
}

func TestReceiptCandidateAcceptsInvoice(t *testing.T) {
	svc := &Service{}
	inv := Message{
		Subject:     "Fwd: Rechnung Juli 2026",
		Attachments: []Attachment{{Filename: "Rechnung_R-00193.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if !svc.isReceiptCandidate(inv) {
		t.Fatal("invoice mail should be a receipt candidate")
	}
	fileOnly := Message{
		Subject:     "Unterlagen",
		Attachments: []Attachment{{Filename: "Invoice-HAFVEN-28751.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if !svc.isReceiptCandidate(fileOnly) {
		t.Fatal("invoice filename should be a receipt candidate")
	}
	htmlInvoice := Message{Subject: "Ihr Zahlungsbeleg Nr. 1537-5151 von FINN GmbH", Text: "Ihr Zahlungsbeleg"}
	if !svc.isReceiptCandidate(htmlInvoice) {
		t.Fatal("invoice mail without pdf should still be checked")
	}
}

func TestReceiptAIKeepsOnlyRecognizedInvoices(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		if strings.Contains(strings.ToLower(body), "rechnung") || strings.Contains(strings.ToLower(body), "invoice") {
			return `{"receipt":true,"reason":"invoice attached","confidence":0.91}`, nil
		}
		return `{"receipt":false,"reason":"not a receipt","confidence":0.88}`, nil
	})
	invoice := Message{
		Subject:     "Fwd: Rechnung Juli 2026",
		Text:        "anbei die Rechnung",
		Attachments: []Attachment{{Filename: "Rechnung_R-00193.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if !svc.isReceiptCandidate(invoice) {
		t.Fatal("AI should keep an invoice")
	}
	profile := Message{
		Subject:     "Java-Unterstützung für Ihre Kundenprojekte",
		Text:        "anbei das Profil",
		Attachments: []Attachment{{Filename: "Marcus-Biel-Profil-2026-Deutsch.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if svc.isReceiptCandidate(profile) {
		t.Fatal("AI should drop a profile pdf")
	}
	sig := Message{
		Subject:     "Frage zum WordPress-Update",
		Attachments: []Attachment{{Filename: "Signatur allgemein.jpg", ContentType: "image/jpeg", Data: []byte("img")}},
	}
	if svc.isReceiptCandidate(sig) {
		t.Fatal("signature mail must not reach the receipt list")
	}
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		return `{"receipt":false,"reason":"reply about an invoice","confidence":0.9}`, nil
	})
	reply := Message{Subject: "Re: Rechnung Oktober 2026", Text: "Danke, ich brauche noch den ETn."}
	if svc.isReceiptCandidate(reply) {
		t.Fatal("AI rejection must keep invoice correspondence out of the list")
	}
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		return `{"receipt":true,"reason":"contains invoice","confidence":0.9}`, nil
	})
	if svc.isReceiptCandidate(reply) {
		t.Fatal("reply without invoice file must stay out")
	}
	uni := Message{
		Subject:     "Database : University of Vienna",
		Text:        "Please find the paperback image.",
		Attachments: []Attachment{{Filename: "paperback image.jpeg", ContentType: "image/jpeg", Data: []byte("img")}},
	}
	if svc.isReceiptCandidate(uni) {
		t.Fatal("unrelated image mail must stay out even if the model says yes")
	}
	bill := Message{Subject: "Ihr Zahlungsbeleg Nr. 1537-5151 von FINN GmbH", Text: "Zahlungsbeleg 1537-5151 Betrag 288,00 €"}
	if !svc.isReceiptCandidate(bill) {
		t.Fatal("payment receipt mail should stay")
	}
	month := Message{Subject: "Monatsrechnung // Rechnungsnummer 26091058537M8001", Text: "Heute erhältst du deine Monatsrechnung."}
	if !svc.isReceiptCandidate(month) {
		t.Fatal("monthly invoice mail should stay")
	}
}

func TestReceiptTrainingLearnsRejectAndConfirm(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	rejected := Message{
		FromEmail:   "lead@agency.example",
		Subject:     "Projektanfrage",
		Attachments: []Attachment{{Filename: "brief.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if err := svc.appendReceiptTraining(rejected, false); err != nil {
		t.Fatal(err)
	}
	later := Message{
		FromEmail:   "lead@agency.example",
		Subject:     "Noch eine Unterlage",
		Attachments: []Attachment{{Filename: "info.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if svc.isReceiptCandidate(later) {
		t.Fatal("rejected sender should stay out without invoice cues")
	}
	invoice := later
	invoice.Subject = "Rechnung 18"
	if !svc.isReceiptCandidate(invoice) {
		t.Fatal("invoice cue must still win after a reject")
	}
	if err := svc.appendReceiptTraining(Message{FromEmail: "billing@shop.example", Subject: "Beleg"}, true); err != nil {
		t.Fatal(err)
	}
	trained := Message{
		FromEmail:   "billing@shop.example",
		Subject:     "Ihre Unterlagen",
		Attachments: []Attachment{{Filename: "scan.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	if !svc.isReceiptCandidate(trained) {
		t.Fatal("confirmed sender should train later document mail")
	}
}
