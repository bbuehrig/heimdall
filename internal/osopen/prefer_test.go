package osopen

import "testing"

func TestPreferredDarwinAppLibreOfficeFallback(t *testing.T) {
	// We can't assume apps exist; only check that when neither MS nor LO exists
	// we get a warning for Office files.
	if darwinAppExists("Microsoft Word") || darwinAppExists("LibreOffice") {
		t.Skip("Word or LibreOffice installed — skip negative path")
	}
	app, warn := preferredDarwinApp("/tmp/x.docx")
	if app != "" || warn == "" {
		t.Fatalf("app=%q warn=%q", app, warn)
	}
}
