package docsapi

import (
	"testing"

	"heimdall/docs"
)

func TestNormalizeLang(t *testing.T) {
	if got := NormalizeLang("de-DE"); got != "de" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeLang("fr"); got != "en" {
		t.Fatalf("fallback got %q", got)
	}
}

func TestLoadEmbeddedGuides(t *testing.T) {
	for _, lang := range []string{"en", "de"} {
		g, err := Load(docs.FS, lang)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if g.Markdown == "" || g.Title == "" {
			t.Fatalf("%s: empty guide", lang)
		}
	}
}
