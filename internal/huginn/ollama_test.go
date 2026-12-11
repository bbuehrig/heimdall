package huginn

import (
	"testing"
	"time"
)

func TestOllamaProviderModels(t *testing.T) {
	p := NewOllamaProvider("http://127.0.0.1:11434", "vision-x", "text-y", time.Second)
	if p.VisionModel() != "vision-x" || p.TextModel() != "text-y" {
		t.Fatalf("got vision=%q text=%q", p.VisionModel(), p.TextModel())
	}
	fallback := NewOllamaProvider("http://127.0.0.1:11434", "vision-only", "", time.Second)
	if fallback.TextModel() != "vision-only" {
		t.Fatalf("empty text model should fall back to vision, got %q", fallback.TextModel())
	}
}
