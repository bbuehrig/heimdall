package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveAndUnarchiveMove(t *testing.T) {
	root := t.TempDir()
	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	store.SetArchiveDir("Archiv")

	path := filepath.Join(root, "Rechnungen", "r1.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invoice-body"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, _, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}

	archived, err := store.Archive(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !archived.Archived {
		t.Fatal("expected archived flag")
	}
	if archived.PreArchivePath != "Rechnungen/r1.txt" {
		t.Fatalf("pre path %q", archived.PreArchivePath)
	}
	if archived.RelativePath != "Archiv/Rechnungen/r1.txt" {
		t.Fatalf("rel path %q", archived.RelativePath)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("expected original removed")
	}
	if _, err := os.Stat(store.AbsPath(archived.RelativePath)); err != nil {
		t.Fatal(err)
	}

	active, err := store.ListActive()
	if err != nil || len(active) != 0 {
		t.Fatalf("active=%d err=%v", len(active), err)
	}
	archList, err := store.ListArchived()
	if err != nil || len(archList) != 1 {
		t.Fatalf("archived=%d err=%v", len(archList), err)
	}

	restored, err := store.Unarchive(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Archived || restored.PreArchivePath != "" {
		t.Fatalf("still archived: %+v", restored)
	}
	if restored.RelativePath != "Rechnungen/r1.txt" {
		t.Fatalf("restored path %q", restored.RelativePath)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "invoice-body" {
		t.Fatalf("restored content err=%v body=%q", err, raw)
	}
}
