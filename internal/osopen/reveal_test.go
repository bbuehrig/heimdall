package osopen

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRevealCommandDarwin(t *testing.T) {
	name, args, err := revealCommand("darwin", "/tmp/doc.docx")
	if err != nil {
		t.Fatal(err)
	}
	if name != "open" || len(args) != 2 || args[0] != "-R" || args[1] != "/tmp/doc.docx" {
		t.Fatalf("got %s %v", name, args)
	}
}

func TestRevealCommandWindows(t *testing.T) {
	p := `C:\data\invoice.docx`
	name, args, err := revealCommand("windows", p)
	if err != nil {
		t.Fatal(err)
	}
	if name != "explorer" || len(args) != 1 || args[0] != "/select,"+p {
		t.Fatalf("got %s %v", name, args)
	}
}

func TestRevealCommandLinux(t *testing.T) {
	abs := "/home/u/docs/a.docx"
	name, args, err := revealCommand("linux", abs)
	if err != nil {
		t.Fatal(err)
	}
	if name != "dbus-send" {
		t.Fatalf("name=%s", name)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "org.freedesktop.FileManager1.ShowItems") {
		t.Fatalf("missing ShowItems: %v", args)
	}
	if !strings.Contains(joined, "file://"+filepath.ToSlash(abs)) {
		t.Fatalf("missing file uri: %v", args)
	}
}

func TestRevealCommandUnsupported(t *testing.T) {
	_, _, err := revealCommand("plan9", "/x")
	if err == nil {
		t.Fatal("expected error")
	}
}
