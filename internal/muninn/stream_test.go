package muninn

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"heimdall/internal/storage"
)

func TestStreamSearchWildcardProgressive(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}
	files := []struct {
		name, body string
	}{
		{"a.txt", "alpha key one"},
		{"b.txt", "beta plain"},
		{"c.txt", "gamma key two"},
	}
	for _, f := range files {
		path := filepath.Join(root, f.name)
		if err := os.WriteFile(path, []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.IngestFile(path); err != nil {
			t.Fatal(err)
		}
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

	var phases []string
	var lastTotal int
	err = svc.StreamSearch(context.Background(), "*key*", Options{}, func(res storage.SearchResult) error {
		phases = append(phases, res.Phase)
		lastTotal = res.Total
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(phases) < 2 {
		t.Fatalf("expected progressive phases, got %v", phases)
	}
	if phases[0] != "start" {
		t.Fatalf("expected start first, got %v", phases)
	}
	if phases[len(phases)-1] != "done" {
		t.Fatalf("last phase=%q", phases[len(phases)-1])
	}
	if lastTotal < 2 {
		t.Fatalf("expected >=2 key hits, got %d", lastTotal)
	}
}
