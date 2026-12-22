package huginn

import (
	"os"
	"strings"
	"testing"
)

func writeFile(path, body string) error {
	return os.WriteFile(path, []byte(body), 0o644)
}

func TestUsablePDFText(t *testing.T) {
	if usablePDFText("abc") {
		t.Fatal("short text should be unusable")
	}
	long := stringsRepeat("Rechnung Betrag Euro Datum Lieferant ", 5)
	if !usablePDFText(long) {
		t.Fatal("letter-rich text should be usable")
	}
}

func TestLoadMediaUsesCachedPlainText(t *testing.T) {
	got, err := loadMedia("/no/such/file.xlsx", 3, "cached cell text Acme", "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "text" || got.Text != "cached cell text Acme" || got.Source != "xlsx" {
		t.Fatalf("unexpected %+v", got)
	}
}

func TestLoadMediaReextractsStaleEML(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/mail.eml"
	raw := "From: Harbor Supplies GmbH <rechnung@harbor.example>\r\n" +
		"Subject: Rechnung 12188\r\n" +
		"Date: Fri, 06 Nov 2026 12:35:30 +0100\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\n" +
		"anbei die Rechnung.\r\n"
	if err := writeFile(path, raw); err != nil {
		t.Fatal(err)
	}
	got, err := loadMedia(path, 3, "Return-Path: <bounce@example.com>\nReceived: from mail", "text")
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != "eml" {
		t.Fatalf("source=%q", got.Source)
	}
	if !strings.Contains(got.Text, "Subject: Rechnung 12188") {
		t.Fatalf("text=%q", got.Text)
	}
	if strings.Contains(got.Text, "Return-Path:") {
		t.Fatalf("stale raw cache leaked: %q", got.Text)
	}
}

func TestTruncateForClassify(t *testing.T) {
	short := "hello"
	got, trunc := truncateForClassify(short)
	if trunc || got != short {
		t.Fatalf("short text should pass through, got trunc=%v %q", trunc, got)
	}
	big := stringsRepeat("Netzbetreiber Zeile\n", 2000)
	got, trunc = truncateForClassify(big)
	if !trunc {
		t.Fatal("expected truncation")
	}
	if len(got) <= maxClassifyTextBytes {
		t.Fatalf("truncated marker should make result longer than cap prefix, len=%d", len(got))
	}
	if got[:maxClassifyTextBytes] != big[:maxClassifyTextBytes] {
		t.Fatal("prefix mismatch")
	}
}

func stringsRepeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
