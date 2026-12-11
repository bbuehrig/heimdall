package extract

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileTextPlain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("Hallo Welt Rechnung"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, text, err := FileText(path)
	if err != nil {
		t.Fatal(err)
	}
	if src != "text" || text != "Hallo Welt Rechnung" {
		t.Fatalf("got src=%q text=%q", src, text)
	}
}
