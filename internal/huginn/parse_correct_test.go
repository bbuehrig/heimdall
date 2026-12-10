package huginn

import "testing"

func TestExtractCorrectedText(t *testing.T) {
	raw := `{"corrected_text":"Bundesamt für Justiz\nApostille"}`
	got := extractCorrectedText(raw)
	if got != "Bundesamt für Justiz\nApostille" {
		t.Fatalf("got %q", got)
	}
}

func TestIsOCRSource(t *testing.T) {
	if !isOCRSource("pdf-ocr") || !isOCRSource("pdf-ocr+correct") {
		t.Fatal("expected pdf-ocr sources")
	}
	if isOCRSource("pdf-text") {
		t.Fatal("digital pdf-text should not be corrected by default path")
	}
}
