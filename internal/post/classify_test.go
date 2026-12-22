package post

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJournalSortsByMailDateDescending(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	older := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	if err := svc.appendJournal(JournalEntry{ID: "old", Date: older, Subject: "alt", Reason: "rule:Alt", ProcessedAt: newer}); err != nil {
		t.Fatal(err)
	}
	if err := svc.appendJournal(JournalEntry{ID: "skip", Date: newer, Subject: "klassifiziert", Reason: "huginn", ProcessedAt: newer}); err != nil {
		t.Fatal(err)
	}
	if err := svc.appendJournal(JournalEntry{ID: "new", Date: newer, Subject: "neu", Reason: "rule:Neu", ProcessedAt: older}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Journal(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "new" || got[1].ID != "old" {
		t.Fatalf("order=%v", got)
	}
}

func TestClassifyBackupAndDeleteRules(t *testing.T) {
	st := DefaultSettings()
	fail := Classify(st, Message{Subject: "Hyper Backup fehlgeschlagen", FromEmail: "nas@example.test"})
	if fail.Class != ClassImportant || !fail.SaveNAS {
		t.Fatalf("failed backup: %+v", fail)
	}
	ok := Classify(st, Message{Subject: "Hyper Backup erfolgreich", Text: "Backup completed"})
	if ok.Class != ClassDelete || ok.IMAPFolder != "Gelöscht/Backup" || ok.SaveNAS {
		t.Fatalf("ok backup: %+v", ok)
	}
	wp := Classify(st, Message{Subject: "WordPress update", FromEmail: "wordpress@blog.example"})
	if wp.Class != ClassDelete || wp.IMAPFolder != "Gelöscht/Wordpress" {
		t.Fatalf("wordpress: %+v", wp)
	}
}

func TestClassifyReceiptAndIntermediary(t *testing.T) {
	st := DefaultSettings()
	rec := Classify(st, Message{
		Subject:     "Ihre Rechnung",
		Attachments: []Attachment{{Filename: "rechnung.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	})
	if rec.Class != ClassReceipt || rec.NASDir != "Mail/Belege" || rec.MailDir != "Mail/Belege/Mails" || !rec.SaveFiles || rec.Pending {
		t.Fatalf("receipt: %+v", rec)
	}
	unclear := Classify(st, Message{
		Subject:     "Unterlagen",
		Attachments: []Attachment{{Filename: "scan.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	})
	if unclear.Class != ClassReceipt || !unclear.Pending || unclear.SaveNAS {
		t.Fatalf("pending receipt: %+v", unclear)
	}
	inv := Classify(st, Message{FromEmail: "lead@agency.example", Subject: "Projektanfrage Website Relaunch"})
	if inv.Class != ClassIntermediary || inv.NASDir != "Mail/Vermittler" {
		t.Fatalf("intermediary: %+v", inv)
	}
	unk := Classify(st, Message{Subject: "Hallo", FromEmail: "someone@example.test"})
	if unk.Class != ClassReview || unk.IMAPFolder != "Heimdall/Pruefen" || unk.SaveNAS {
		t.Fatalf("review: %+v", unk)
	}
}

func TestTrainingOverridesSender(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.appendTraining(TrainExample{FromEmail: "lead@agency.example", Class: ClassIntermediary}); err != nil {
		t.Fatal(err)
	}
	dec := svc.classifyMessage(DefaultSettings(), Message{FromEmail: "lead@agency.example", Subject: "Hallo"})
	if dec.Class != ClassIntermediary || dec.Reason != "trained" {
		t.Fatalf("trained: %+v", dec)
	}
}

func TestFailedBackupBeatsTraining(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.appendTraining(TrainExample{FromEmail: "nas@example.test", Class: ClassDelete}); err != nil {
		t.Fatal(err)
	}
	dec := svc.classifyMessage(DefaultSettings(), Message{
		FromEmail: "nas@example.test",
		Subject:   "Hyper Backup fehlgeschlagen",
	})
	if dec.Class != ClassImportant || dec.Reason != "backup-failed" {
		t.Fatalf("failed backup must stay important: %+v", dec)
	}
}

func TestCustomerMailIsCorrespondence(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc.SetContacts(func() []Contact {
		return []Contact{{
			Name:    "I-CON GmbH",
			Emails:  []string{"sabine@i-con.example"},
			Domains: []string{"i-con.example"},
		}}
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{
		From:      "Sabine Dreiling <sabine@i-con.example>",
		FromEmail: "sabine@i-con.example",
		Subject:   "Termin nächste Woche",
		Text:      "Können wir den Workshop verschieben?",
	})
	if dec.Class != ClassCorrespondence || !dec.SaveNAS || dec.NASDir != "Mail/Korrespondenz/I-CON GmbH" {
		t.Fatalf("customer mail: %+v", dec)
	}
}

func TestTaxAdvisorCueIsCorrespondence(t *testing.T) {
	dec := Classify(DefaultSettings(), Message{
		From:      "Kanzlei Beispiel <info@steuer.example>",
		FromEmail: "info@steuer.example",
		Subject:   "Unterlagen Jahresabschluss",
		Text:      "Ihr Steuerberater benötigt noch die Kontoauszüge.",
	})
	if dec.Class != ClassCorrespondence || dec.NASDir != "Mail/Korrespondenz" {
		t.Fatalf("tax advisor: %+v", dec)
	}
}

func TestLLMClassifiesUnclearMail(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		return `{"class":"intermediary","reason":"agency inquiry","confidence":0.0}`, nil
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{FromEmail: "scout@partner.example", Subject: "Kurzes Kennenlernen", Text: "Wir betreuen Kunden und suchen Umsetzungspartner."})
	if dec.Class != ClassIntermediary {
		t.Fatalf("llm: %+v", dec)
	}
}

func TestLLMReadsContentEvenWhenHeuristicMatches(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	var sawBody string
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		sawBody = body
		return `{"class":"correspondence","reason":"support reply with pdf","confidence":0.88}`, nil
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{
		From:        "FINN Support <help@finn.example>",
		FromEmail:   "help@finn.example",
		Subject:     "Ihre Anfrage ist bei uns eingegangen",
		Text:        "<p>Vielen Dank für Ihre Nachricht. Wir melden uns.</p>",
		Attachments: []Attachment{{Filename: "hinweis.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	})
	if dec.Class != ClassCorrespondence || dec.Reason != "support reply with pdf" {
		t.Fatalf("llm content: %+v", dec)
	}
	if !strings.Contains(sawBody, "Vielen Dank") || strings.Contains(sawBody, "<p>") {
		t.Fatalf("llm body: %q", sawBody)
	}
}

func TestWordpressSkipsLLM(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		called = true
		return `{"class":"review","reason":"unsure","confidence":0.2}`, nil
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{Subject: "WordPress update", FromEmail: "wordpress@blog.example"})
	if called || dec.Class != ClassDelete {
		t.Fatalf("wordpress: called=%v dec=%+v", called, dec)
	}
}

func TestTrainingExampleReachesModel(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.appendTraining(TrainExample{
		FromEmail: "alerts@monitor.example",
		Subject:   "Website is down",
		Snippet:   "host unreachable",
		Class:     ClassImportant,
	}); err != nil {
		t.Fatal(err)
	}
	var sawBody string
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		sawBody = body
		return `{"class":"important","reason":"site down","confidence":0.9}`, nil
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{
		FromEmail: "status@other-monitor.example",
		Subject:   "Website is down",
		Text:      "The host is unreachable.",
	})
	if dec.Class != ClassImportant {
		t.Fatalf("trained topic: %+v", dec)
	}
	if !strings.Contains(sawBody, "Website is down") || !strings.Contains(sawBody, "important") {
		t.Fatalf("training example missing from model body: %q", sawBody)
	}
}

func TestTrainStoresMailSnippet(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	rel := "Mail/Wichtig/note.eml"
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := []byte("From: alerts@monitor.example\r\nSubject: Website is down\r\n\r\nHost unreachable.\r\n")
	if err := os.WriteFile(abs, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := svc.appendJournal(JournalEntry{
		ID: "j1", From: "alerts@monitor.example", FromEmail: "alerts@monitor.example",
		Subject: "Website is down", Class: ClassReview, Paths: []string{rel},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Train("j1", ClassImportant); err != nil {
		t.Fatal(err)
	}
	examples := svc.loadTraining()
	if len(examples) != 1 || !strings.Contains(examples[0].Snippet, "Host unreachable") {
		t.Fatalf("training=%+v", examples)
	}
}

func TestFailedBackupSkipsLLM(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	svc.SetAnalyzer(func(ctx context.Context, prompt, body string) (string, error) {
		called = true
		return `{"class":"delete","reason":"backup ok","confidence":0.99}`, nil
	})
	dec := svc.classifyMessage(DefaultSettings(), Message{Subject: "Hyper Backup fehlgeschlagen", FromEmail: "nas@example.test"})
	if called || dec.Class != ClassImportant {
		t.Fatalf("failed backup: called=%v dec=%+v", called, dec)
	}
}

func TestSaveCorrespondenceWritesPartyFolder(t *testing.T) {
	root := t.TempDir()
	st := DefaultSettings()
	msg := Message{
		From:      "FINN Support <help@finn.example>",
		FromEmail: "help@finn.example",
		Subject:   "Vertragsänderung",
		Raw:       []byte("From: help@finn.example\r\n\r\nBitte prüfen"),
	}
	dec := DecisionFor(st, ClassCorrespondence, "huginn")
	dec.NASDir = joinRel(dec.NASDir, "FINN Support")
	paths, err := SaveDecision(root, st, msg, dec)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || !strings.HasPrefix(paths[0], "Mail/Korrespondenz/FINN Support/") {
		t.Fatalf("paths=%v", paths)
	}
}

func TestSaveDecisionWritesReceiptAndMail(t *testing.T) {
	root := t.TempDir()
	st := DefaultSettings()
	msg := Message{
		FromEmail:   "billing@shop.example",
		Subject:     "Rechnung 12",
		Date:        time.Date(2026, 8, 12, 9, 0, 0, 0, time.Local),
		Raw:         []byte("From: billing@shop.example\r\n\r\nPDF folgt"),
		Attachments: []Attachment{{Filename: "rechnung.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.4")}},
	}
	dec := Classify(st, msg)
	paths, err := SaveDecision(root, st, msg, dec)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("paths=%v", paths)
	}
	if paths[0] != "Mail/Belege/2026/08/rechnung.pdf" {
		t.Fatalf("receipt path=%s", paths[0])
	}
	for _, p := range paths {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestParseMultipartAttachment(t *testing.T) {
	raw := []byte("From: Shop <billing@shop.example>\r\n" +
		"Subject: Rechnung\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=abc\r\n" +
		"\r\n" +
		"--abc\r\n" +
		"Content-Type: text/plain\r\n\r\n" +
		"anbei\r\n" +
		"--abc\r\n" +
		"Content-Type: application/pdf; name=\"beleg.pdf\"\r\n" +
		"Content-Disposition: attachment; filename=\"beleg.pdf\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" +
		"JVBERi0xLjQ=\r\n" +
		"--abc--\r\n")
	msg, err := ParseMessage(7, raw)
	if err != nil {
		t.Fatal(err)
	}
	if msg.FromEmail != "billing@shop.example" || len(msg.Attachments) != 1 || msg.Attachments[0].Filename != "beleg.pdf" {
		t.Fatalf("parsed=%+v", msg)
	}
	if string(msg.Attachments[0].Data) != "%PDF-1.4" {
		t.Fatalf("pdf=%q", msg.Attachments[0].Data)
	}
}

func TestDecodeCharsetISO88591(t *testing.T) {
	raw := []byte("From: a@b.test\r\n" +
		"Subject: Test\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=iso-8859-1\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n" +
		"\r\n" +
		"Zur Erf=FCllung der Anforderungen\r\n")
	msg, err := ParseMessage(1, raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.Text, "Erfüllung") {
		t.Fatalf("text=%q", msg.Text)
	}
}

func TestAttachmentContentTypeDetectsPDF(t *testing.T) {
	got := attachmentContentType("26-B001-101679797-97767592.PDF", "application/octet-stream", []byte("%PDF-1.3\n"))
	if got != "application/pdf" {
		t.Fatalf("ct=%q", got)
	}
}

func TestParsePrefersHTMLForDisplay(t *testing.T) {
	raw := []byte("From: FINN <receipts@finn.example>\r\n" +
		"Subject: Ihr Zahlungsbeleg\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=alt\r\n" +
		"\r\n" +
		"--alt\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		"Zahlungsbeleg 12,00 EUR\r\n" +
		"--alt\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n\r\n" +
		"<html><body><h1>Zahlungsbeleg</h1><p><strong>12,00 €</strong></p></body></html>\r\n" +
		"--alt--\r\n")
	msg, err := ParseMessage(8, raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.Text, "Zahlungsbeleg") || strings.Contains(msg.Text, "<h1>") {
		t.Fatalf("plain=%q", msg.Text)
	}
	if !strings.Contains(msg.HTML, "<h1>Zahlungsbeleg</h1>") {
		t.Fatalf("html=%q", msg.HTML)
	}
}
