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
