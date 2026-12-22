package extract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEMLTextParsesHeadersAndBody(t *testing.T) {
	raw := "" +
		"Return-Path: <bounce@example.com>\r\n" +
		"Received: from mail.example by mx.example\r\n" +
		"From: \"Harbor Supplies GmbH\" <rechnung@harbor.example>\r\n" +
		"To: rechnung@nordlicht.example\r\n" +
		"Date: Fri, 06 Nov 2026 12:35:30 +0100\r\n" +
		"Subject: =?UTF-8?Q?Rechnung_12188_der_Harbor_Supplies?=\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=\"b1\"\r\n" +
		"\r\n" +
		"--b1\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n" +
		"\r\n" +
		"Guten Tag,\r\n" +
		"anbei die Rechnung 12188 =C3=BCber 41,30 EUR.\r\n" +
		"--b1\r\n" +
		"Content-Type: application/pdf; name=\"Rechnung-12188.pdf\"\r\n" +
		"Content-Disposition: attachment; filename=\"Rechnung-12188.pdf\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n" +
		"\r\n" +
		"JVBERi0xLjQK\r\n" +
		"--b1--\r\n"

	dir := t.TempDir()
	path := filepath.Join(dir, "mail.eml")
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	src, text, err := FileText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "eml" {
		t.Fatalf("source=%q", src)
	}
	for _, want := range []string{
		"From: \"Harbor Supplies GmbH\" <rechnung@harbor.example>",
		"Subject: Rechnung 12188 der Harbor Supplies",
		"Date: 2026-11-06",
		"anbei die Rechnung 12188 über 41,30 EUR.",
		"Rechnung-12188.pdf",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	for _, bad := range []string{"Return-Path:", "Received:", "JVBERi0xLjQK"} {
		if strings.Contains(text, bad) {
			t.Fatalf("raw transport %q leaked into:\n%s", bad, text)
		}
	}
}
