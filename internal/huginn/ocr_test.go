package huginn

import (
	"strings"
	"testing"
)

func TestCleanupOCRTextCollapsesRepeats(t *testing.T) {
	in := "Apostille\nApostil\nApostil\nApostil\nApostil\nName: Test"
	out := cleanupOCRText(in)
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "Apostil" {
			n++
		}
	}
	if n > 2 {
		t.Fatalf("expected collapsed Apostil lines, got %d in:\n%s", n, out)
	}
	if !strings.Contains(out, "Name: Test") {
		t.Fatalf("lost trailing content: %s", out)
	}
}
