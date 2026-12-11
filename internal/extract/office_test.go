package extract

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractDOCX(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.docx")
	writeZIP(t, path, map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?><Types></Types>`,
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:r><w:t>Rechnung OfficeProbe an Acme</w:t></w:r></w:p>
    <w:p><w:r><w:t>Betrag 42 Euro</w:t></w:r></w:p>
  </w:body>
</w:document>`,
	})
	src, text, err := OfficeText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "docx" {
		t.Fatalf("source=%s", src)
	}
	if !strings.Contains(text, "OfficeProbe") || !strings.Contains(text, "Betrag") {
		t.Fatalf("unexpected text: %q", text)
	}
}

func TestExtractXLSX(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.xlsx")
	writeZIP(t, path, map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?><Types></Types>`,
		"xl/sharedStrings.xml": `<?xml version="1.0"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2">
  <si><t>Megasuche Spreadsheet Probe</t></si><si><t>VendorX Example Row</t></si>
</sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
  </sheetData>
</worksheet>`,
	})
	src, text, err := OfficeText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "xlsx" {
		t.Fatalf("source=%s", src)
	}
	if !strings.Contains(text, "Megasuche") || !strings.Contains(text, "VendorX") {
		t.Fatalf("unexpected text: %q", text)
	}
}

func TestExtractODT(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.odt")
	writeZIP(t, path, map[string]string{
		"content.xml": `<?xml version="1.0"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
 xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0">
  <office:body><office:text>
    <text:p>AlphaKey OpenDocument Probe</text:p>
    <text:p>Zweite Zeile mit Inhalt</text:p>
  </office:text></office:body>
</office:document-content>`,
	})
	src, text, err := OfficeText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "odt" {
		t.Fatalf("source=%s", src)
	}
	if !strings.Contains(text, "AlphaKey") || !strings.Contains(text, "Zweite Zeile") {
		t.Fatalf("unexpected text: %q", text)
	}
}

func TestExtractRTF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.rtf")
	body := `{\rtf1\ansi\deff0 {\fonttbl {\f0 Times;}}
\f0\fs24 GammaKey RTF Dokument mit genug Buchstaben hier.}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	src, text, err := OfficeText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "rtf" {
		t.Fatalf("source=%s", src)
	}
	if !strings.Contains(text, "GammaKey") {
		t.Fatalf("unexpected text: %q", text)
	}
}

func writeZIP(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
