package huginn

import "testing"

func TestParseAnalysis(t *testing.T) {
	raw := "```json\n{\"doc_type\":\"invoice\",\"title\":\"Test\",\"summary\":\"s\",\"full_text\":\"hello\",\"tags\":[\"a\"],\"language\":\"de\",\"confidence\":0.9,\"extracted\":{\"amount\":\"10\"}}\n```"
	res, err := parseAnalysis(raw)
	if err != nil {
		t.Fatal(err)
	}
	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	if res.DocType != "invoice" || res.FullText != "hello" || res.Extracted["amount"] != "10" {
		t.Fatalf("unexpected parse result: %+v", res)
	}
}

func TestParseAnalysisNumericAmount(t *testing.T) {
	raw := `{"doc_type":"invoice","title":"R","summary":"s","full_text":"t","tags":["invoice"],"language":"de","confidence":0.9,"extracted":{"amount":236.81,"invoice_number":"R-1"}}`
	res, err := parseAnalysis(raw)
	if err != nil {
		t.Fatal(err)
	}
	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	if res.Extracted["amount"] != "236.81" || res.Extracted["invoice_number"] != "R-1" {
		t.Fatalf("unexpected extracted: %+v", res.Extracted)
	}
}

func TestNormalizeDocTypeEnglish(t *testing.T) {
	cases := map[string]string{
		"Rechnung":     "invoice",
		"rechnung":     "invoice",
		"Kaufrechnung": "invoice",
		"invoice":      "invoice",
		"Quittung":     "receipt",
		"Vertrag":      "contract",
		"Brief":        "letter",
		"E-Mail":       "email",
		"Ausweis":      "id",
		"weird":        "other",
	}
	for in, want := range cases {
		if got := normalizeDocType(in); got != want {
			t.Fatalf("normalizeDocType(%q)=%q, want %q", in, got, want)
		}
	}
}
