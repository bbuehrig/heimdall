package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIngestFillsPlainText(t *testing.T) {
	root := t.TempDir()
	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "sheet.csv")
	body := "name,city\nAcme,Berlin\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, changed, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected new ingest")
	}
	if doc.PlainTextSource != "text" {
		t.Fatalf("source=%q", doc.PlainTextSource)
	}
	if !strings.Contains(doc.PlainText, "Acme") {
		t.Fatalf("plain text missing Acme: %q", doc.PlainText)
	}
}
