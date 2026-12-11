package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIngestAndVersion(t *testing.T) {
	root := t.TempDir()
	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "invoice.txt")
	if err := os.WriteFile(path, []byte("version-1"), 0o644); err != nil {
		t.Fatal(err)
	}

	doc, changed, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || doc.VersionCount != 1 {
		t.Fatalf("expected first version, got changed=%v count=%d", changed, doc.VersionCount)
	}

	doc2, changed, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("identical content should not create a version")
	}
	if doc2.ID != doc.ID {
		t.Fatal("document id changed unexpectedly")
	}

	if err := os.WriteFile(path, []byte("version-2"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc3, changed, err := store.IngestFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || doc3.VersionCount != 2 {
		t.Fatalf("expected second version, got changed=%v count=%d", changed, doc3.VersionCount)
	}

	versions, err := store.ListVersions(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 {
		t.Fatalf("expected 2 snapshot files, got %d", len(versions))
	}
	if versions[0].Number != 1 || versions[1].Number != 2 {
		t.Fatalf("unexpected numbering: %+v", versions)
	}
	if versions[0].CreatedAt.IsZero() || versions[1].CreatedAt.IsZero() {
		t.Fatal("expected version timestamps")
	}

	snap, ver, err := store.VersionSnapshot(doc.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if ver.Number != 1 {
		t.Fatalf("snapshot meta: %+v", ver)
	}
	raw, err := os.ReadFile(snap)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "version-1" {
		t.Fatalf("snapshot content %q", raw)
	}

	restored, err := store.RestoreVersion(doc.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "version-1" {
		t.Fatalf("restore wrote %q", got)
	}
	if restored.CurrentHash == "" {
		t.Fatal("expected restored hash")
	}

	if err := store.Delete(doc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("expected working copy removed")
	}
	gone, err := store.Get(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gone != nil {
		t.Fatal("expected sidecar removed")
	}
}
