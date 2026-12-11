package extract

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractIWorkPreviewOCR(t *testing.T) {
	root := filepath.Join("..", "..", "data", "test")
	matches, _ := filepath.Glob(filepath.Join(root, "*.pages"))
	if len(matches) == 0 {
		t.Skip("no sample .pages in data/test")
	}
	if _, err := os.Stat(matches[0]); err != nil {
		t.Skip(err)
	}
	src, text, err := OfficeText(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if text == "" {
		t.Fatal("empty text")
	}
	if src != "iwork-preview-ocr" && src != "iwork-preview-pdf" && src != "iwork-export-pdf" && src != "iwork-iwa" {
		t.Fatalf("unexpected source %q", src)
	}
	t.Logf("source=%s chars=%d head=%q", src, len(text), trimHead(text, 80))
}

func trimHead(s string, n int) string {
	s = filepath.ToSlash(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
