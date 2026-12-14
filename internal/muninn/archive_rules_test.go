package muninn

import (
	"testing"
	"time"

	"heimdall/internal/core"
	"heimdall/internal/storage"
)

func TestParseAgeDuration(t *testing.T) {
	d, err := ParseAgeDuration("10y")
	if err != nil || d != 10*365*24*time.Hour {
		t.Fatalf("10y: %v %v", d, err)
	}
	d, err = ParseAgeDuration("365d")
	if err != nil || d != 365*24*time.Hour {
		t.Fatalf("365d: %v %v", d, err)
	}
	d, err = ParseAgeDuration("48h")
	if err != nil || d != 48*time.Hour {
		t.Fatalf("48h: %v %v", d, err)
	}
}

func TestMatchArchiveRulesByTypeAndAge(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	docs := []storage.Document{
		{
			ID: "inv-old", DocType: "invoice", RelativePath: "a.pdf",
			CreatedAt: now.Add(-400 * 24 * time.Hour),
		},
		{
			ID: "inv-new", DocType: "invoice", RelativePath: "b.pdf",
			CreatedAt: now.Add(-10 * 24 * time.Hour),
		},
		{
			ID: "tax-old", DocType: "tax", RelativePath: "c.pdf",
			CreatedAt: now.Add(-400 * 24 * time.Hour),
		},
		{
			ID: "any-old", DocType: "letter", RelativePath: "d.pdf",
			Extracted: map[string]string{"date": "2010-01-15"},
		},
	}
	rules := []core.ArchiveRule{
		{DocTypes: []string{"invoice"}, OlderThan: "365d"},
		{OlderThan: "5y"},
	}
	hits, err := MatchArchiveRules(docs, rules, now)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, h := range hits {
		got[h.DocumentID] = h.RuleIndex
	}
	if got["inv-old"] != 0 {
		t.Fatalf("inv-old: %+v", got)
	}
	if _, ok := got["inv-new"]; ok {
		t.Fatal("inv-new should not match")
	}
	if _, ok := got["tax-old"]; ok {
		t.Fatal("tax-old too young for 5y catch-all")
	}
	if got["any-old"] != 1 {
		t.Fatalf("any-old should match catch-all: %+v", got)
	}
}
