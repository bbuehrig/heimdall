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

func TestIncrementalSyncSkipsUnchanged(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("alpha beta gamma"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, _, err := store.IngestFile(path)
	if err != nil {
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
	n1, _ := svc.Count()
	if n1 != 1 {
		t.Fatalf("indexed=%d", n1)
	}

	// Second start should incremental-no-op (same updated_at).
	svc2, err := New(store, log)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc2.Stop(context.Background()) }()
	if err := svc2.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	n2, _ := svc2.Count()
	if n2 != 1 {
		t.Fatalf("after sync indexed=%d", n2)
	}

	doc.Title = "Updated title"
	doc.UpdatedAt = time.Now().UTC()
	if err := store.Save(doc); err != nil {
		t.Fatal(err)
	}
	if err := svc2.ensureFresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	res, err := svc2.Search("Updated", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total < 1 {
		t.Fatal("expected hit after incremental upsert")
	}
}
