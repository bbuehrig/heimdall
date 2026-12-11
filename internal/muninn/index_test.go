package muninn

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"heimdall/internal/storage"
)

func TestSearchFTS(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "rechnungen", "acme.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invoice body"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, _, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.Title = "Rechnung 42 – Acme an Beta"
	doc.DocType = "invoice"
	doc.Tags = []string{"steuer", "einkauf"}
	doc.Summary = "Monatsrechnung Acme"
	doc.Extracted = map[string]string{"invoice_number": "42", "vendor": "Acme GmbH"}
	doc.Analysis = &storage.AnalysisResult{
		FullText:   "Betrag netto 100 Euro MwSt",
		AnalyzedAt: time.Now().UTC(),
	}
	doc.NeedsAnalyze = false
	if err := store.Save(doc); err != nil {
		t.Fatal(err)
	}

	other := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(other, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.IngestFile(other); err != nil {
		t.Fatal(err)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc, err := New(store, log)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Stop(context.Background()) }()
	if err := svc.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	res, err := svc.Search("Acme", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total < 1 || res.Hits[0].ID != doc.ID {
		t.Fatalf("expected Acme hit, got %+v", res)
	}

	typed, err := svc.Search("type:invoice tag:steuer", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if typed.Total != 1 {
		t.Fatalf("expected type+tag filter hit, got %d", typed.Total)
	}

	pathHit, err := svc.Search("path:rechnungen", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if pathHit.Total != 1 {
		t.Fatalf("expected path hit, got %d", pathHit.Total)
	}

	scoped, err := svc.Search("Acme", Options{PathPrefix: "rechnungen"})
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Total != 1 || scoped.PathPrefix != "rechnungen" {
		t.Fatalf("expected scoped hit under rechnungen, got %+v", scoped)
	}
	outside, err := svc.Search("Acme", Options{PathPrefix: "other"})
	if err != nil {
		t.Fatal(err)
	}
	if outside.Total != 0 {
		t.Fatalf("expected no hits outside folder, got %d", outside.Total)
	}

	full, err := svc.Search("MwSt", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if full.Total != 1 {
		t.Fatalf("expected full_text hit, got %d", full.Total)
	}

	prefix, err := svc.Search("Acme*", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if prefix.Total < 1 {
		t.Fatalf("expected prefix wildcard hit, got %d", prefix.Total)
	}

	suffix, err := svc.Search("*cme*", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if suffix.Total < 1 {
		t.Fatalf("expected glob wildcard hit, got %d", suffix.Total)
	}

	if err := svc.Delete(doc.ID); err != nil {
		t.Fatal(err)
	}
	gone, err := svc.Search("Acme", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if gone.Total != 0 {
		t.Fatalf("expected no hits after delete, got %d", gone.Total)
	}
}
