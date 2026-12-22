package post

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMailRulesFileDeleteAndPartialOverview(t *testing.T) {
	st := DefaultSettings()
	st.Rules = []MailRule{
		{ID: "tax", Name: "Steuerberater", Enabled: true, Domain: "steuer.example", Action: ActionFile, Folder: "Mail/Steuerberater"},
		{ID: "wp", Name: "WordPress", Enabled: true, Subject: "wordpress", Action: ActionDelete},
		{ID: "pair", Name: "Shop Hinweis", Enabled: true, From: "news@shop.example", Subject: "Rechnung", Action: ActionDelete, ElseOverview: true},
		{ID: "body", Name: "Backup Hinweis", Enabled: true, Body: "volume offline", Action: ActionOverview},
	}
	st = normalizeSettings(st)

	filed, ok := matchRules(st, Message{FromEmail: "info@steuer.example", Subject: "Unterlagen"})
	if !ok || !filed.SaveNAS || filed.NASDir != "Mail/Steuerberater" || filed.DeleteIMAP {
		t.Fatalf("domain file: ok=%v dec=%+v", ok, filed)
	}

	deleted, ok := matchRules(st, Message{Subject: "[WordPress] Plugin updated"})
	if !ok || !deleted.DeleteIMAP || deleted.Class != ClassDelete || deleted.IMAPFolder != "Gelöscht" {
		t.Fatalf("subject delete: ok=%v dec=%+v", ok, deleted)
	}

	full, ok := matchRules(st, Message{FromEmail: "news@shop.example", Subject: "Ihre Rechnung"})
	if !ok || !full.DeleteIMAP || full.IMAPFolder != "Gelöscht" {
		t.Fatalf("from+subject delete: ok=%v dec=%+v", ok, full)
	}

	partial, ok := matchRules(st, Message{FromEmail: "news@shop.example", Subject: "Newsletter"})
	if !ok || partial.Class != ClassReview || partial.DeleteIMAP || !strings.HasPrefix(partial.Reason, "rule-partial:") {
		t.Fatalf("partial overview: ok=%v dec=%+v", ok, partial)
	}

	body, ok := matchRules(st, Message{Subject: "Status", Text: "The volume offline warning remains."})
	if !ok || body.Class != ClassReview {
		t.Fatalf("body overview: ok=%v dec=%+v", ok, body)
	}

	htmlBody, ok := matchRules(st, Message{
		Subject: "Status",
		HTML:    "<p>The volume offline warning remains.</p>",
	})
	if !ok || htmlBody.Class != ClassReview {
		t.Fatalf("html body overview: ok=%v dec=%+v", ok, htmlBody)
	}
}

func TestClassifyMessageUsesRulesBeforeTraining(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	st := DefaultSettings()
	st.Rules = []MailRule{{ID: "tax", Name: "Steuerberater", Enabled: true, Domain: "steuer.example", Action: ActionFile, Folder: "Mail/Steuerberater"}}
	if err := svc.appendTraining(TrainExample{FromEmail: "info@steuer.example", Class: ClassUnimportant}); err != nil {
		t.Fatal(err)
	}
	dec := svc.classifyMessage(st, Message{FromEmail: "info@steuer.example", Subject: "Frist"})
	if dec.NASDir != "Mail/Steuerberater" || dec.Reason != "rule:Steuerberater" {
		t.Fatalf("rule before training: %+v", dec)
	}
}

func TestIntermediarySavesCompanyAndDateName(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	msg := Message{
		From:      "Hays GmbH <lead@hays.example>",
		FromEmail: "lead@hays.example",
		Subject:   "Projektanfrage Java",
		Date:      time.Date(2026, 12, 18, 11, 0, 0, 0, time.Local),
		Raw:       []byte("From: lead@hays.example\r\nSubject: Projektanfrage Java\r\n\r\nWir suchen."),
	}
	dec := svc.classifyMessage(DefaultSettings(), msg)
	if dec.Class != ClassIntermediary || dec.NASDir != "Mail/Vermittler/Hays GmbH" {
		t.Fatalf("intermediary: %+v", dec)
	}
	paths, err := SaveDecision(root, DefaultSettings(), msg, dec)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || paths[0] != "Mail/Vermittler/Hays GmbH/2026-12-18 Projektanfrage Java.eml" {
		t.Fatalf("paths=%v", paths)
	}
}

func TestPendingReceiptConfirmFilesYearMonth(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte("From: Shop <billing@shop.example>\r\n" +
		"Subject: Unterlagen\r\n" +
		"Date: Fri, 12 Aug 2026 09:00:00 +0200\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=abc\r\n" +
		"\r\n" +
		"--abc\r\n" +
		"Content-Type: text/plain\r\n\r\n" +
		"anbei\r\n" +
		"--abc\r\n" +
		"Content-Type: application/pdf; name=\"scan.pdf\"\r\n" +
		"Content-Disposition: attachment; filename=\"scan.pdf\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" +
		"JVBERi0xLjQ=\r\n" +
		"--abc--\r\n")
	msg, err := ParseMessage(3, raw)
	if err != nil {
		t.Fatal(err)
	}
	entry := JournalEntry{
		ID: "p1", MailboxID: "mb", Mailbox: "Test", From: msg.From, FromEmail: msg.FromEmail,
		Subject: msg.Subject, Date: msg.Date, Class: ClassReceipt, Reason: "receipt", Pending: true,
	}
	if err := svc.storePending(entry, msg); err != nil {
		t.Fatal(err)
	}
	if err := svc.appendJournal(entry); err != nil {
		t.Fatal(err)
	}
	list, err := svc.Receipts()
	if err != nil || len(list) != 1 {
		t.Fatalf("receipts=%v err=%v", list, err)
	}
	got, err := svc.ConfirmReceipt("p1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Pending || got.Class != ClassReceipt || len(got.Paths) == 0 {
		t.Fatalf("confirmed=%+v", got)
	}
	journal, err := svc.Journal(10)
	if err != nil || len(journal) != 1 || journal[0].Reason != "receipt:confirmed" || journal[0].Result != "filed" {
		t.Fatalf("journal=%v err=%v", journal, err)
	}
	if _, err := os.Stat(filepath.Join(root, "Mail", "Belege", "2026", "08", "scan.pdf")); err != nil {
		t.Fatal(err)
	}
	left, err := svc.Receipts()
	if err != nil || len(left) != 0 {
		t.Fatalf("pending left=%v err=%v", left, err)
	}
}

func TestRejectReceiptRemembersInboxMail(t *testing.T) {
	root := t.TempDir()
	svc, err := New(root, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	msg := Message{
		UID: 9, MessageID: "<demo@test>", FromEmail: "shop@example.test",
		Subject: "Unterlagen", Raw: []byte("From: shop@example.test\r\n\r\nscan"),
		Attachments: []Attachment{{Filename: "scan.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
	entry := JournalEntry{ID: "r1", MailboxID: "mb", MessageID: msg.MessageID, UID: msg.UID, Subject: msg.Subject}
	if err := svc.storePending(entry, msg); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RejectReceipt("r1"); err != nil {
		t.Fatal(err)
	}
	rejected := svc.loadSeen(svc.rejectedPath())
	if _, ok := rejected[messageKey("mb", msg)]; !ok {
		t.Fatalf("rejected=%v", rejected)
	}
	list, err := svc.Receipts()
	if err != nil || len(list) != 0 {
		t.Fatalf("receipts=%v err=%v", list, err)
	}
}

func TestMailOpenURLUsesMessageID(t *testing.T) {
	got := mailOpenURL("<abc@example.test>")
	if got != "message://%3Cabc@example.test%3E" {
		t.Fatalf("url=%s", got)
	}
}
