package osopen

import (
	"strings"
	"testing"
)

func TestOpenCommandDarwinFinder(t *testing.T) {
	// Non-office → Finder script (no preferred app).
	name, args, app, warn, err := openCommand("darwin", "/tmp/notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	if name != "osascript" || app != "Finder" || warn != "" {
		t.Fatalf("got name=%s app=%s warn=%q args=%v", name, app, warn, args)
	}
	if args[len(args)-1] != "/tmp/notes.txt" {
		t.Fatalf("path missing: %v", args)
	}
}

func TestOpenCommandWindows(t *testing.T) {
	p := `C:\data\invoice.xlsx`
	name, args, _, _, err := openCommand("windows", p)
	if err != nil {
		t.Fatal(err)
	}
	if name != "cmd" || len(args) != 4 || args[3] != p {
		t.Fatalf("got %s %v", name, args)
	}
}

func TestOpenCommandLinuxXdg(t *testing.T) {
	name, args, _, _, err := openCommand("linux", "/home/u/a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if name != "xdg-open" || len(args) != 1 || args[0] != "/home/u/a.pdf" {
		t.Fatalf("got %s %v", name, args)
	}
}

func TestOpenCommandUnsupported(t *testing.T) {
	_, _, _, _, err := openCommand("plan9", "/x")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestClassifyOffice(t *testing.T) {
	if classifyOffice("a.DOCX") != kindWord {
		t.Fatal("docx")
	}
	if classifyOffice("a.xlsx") != kindExcel {
		t.Fatal("xlsx")
	}
	if classifyOffice("a.pdf") != kindOther {
		t.Fatal("pdf")
	}
}

func TestIworkWarningMentionsFormat(t *testing.T) {
	w := iworkOfficeWarning("Pages", "Word oder LibreOffice")
	if !strings.Contains(w, "Pages") || !strings.Contains(w, "LibreOffice") {
		t.Fatal(w)
	}
}
