package osopen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type officeKind int

const (
	kindOther officeKind = iota
	kindWord
	kindExcel
	kindPowerPoint
	kindOpenDoc
)

func classifyOffice(path string) officeKind {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".doc", ".docx", ".dot", ".dotx", ".docm", ".rtf":
		return kindWord
	case ".xls", ".xlsx", ".xlsm", ".xlt", ".xltx", ".csv":
		return kindExcel
	case ".ppt", ".pptx", ".pps", ".ppsx", ".pot", ".potx":
		return kindPowerPoint
	case ".odt", ".ods", ".odp", ".odg":
		return kindOpenDoc
	default:
		return kindOther
	}
}

func darwinAppExists(name string) bool {
	for _, root := range []string{
		"/Applications",
		filepath.Join(os.Getenv("HOME"), "Applications"),
	} {
		if st, err := os.Stat(filepath.Join(root, name+".app")); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func linuxLibreOffice() string {
	for _, n := range []string{"libreoffice", "soffice"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// preferredDarwinApp returns an .app bundle name (without .app) that edits Office
// formats in place. Empty app means use Finder/default; warning is set when that
// default is likely Pages/Numbers/Keynote import (no round-trip to original format).
func preferredDarwinApp(path string) (app string, warning string) {
	switch classifyOffice(path) {
	case kindWord:
		if darwinAppExists("Microsoft Word") {
			return "Microsoft Word", ""
		}
		if darwinAppExists("LibreOffice") {
			return "LibreOffice", ""
		}
		return "", iworkOfficeWarning("Pages", "Word oder LibreOffice")
	case kindExcel:
		if darwinAppExists("Microsoft Excel") {
			return "Microsoft Excel", ""
		}
		if darwinAppExists("LibreOffice") {
			return "LibreOffice", ""
		}
		return "", iworkOfficeWarning("Numbers", "Excel oder LibreOffice")
	case kindPowerPoint:
		if darwinAppExists("Microsoft PowerPoint") {
			return "Microsoft PowerPoint", ""
		}
		if darwinAppExists("LibreOffice") {
			return "LibreOffice", ""
		}
		return "", iworkOfficeWarning("Keynote", "PowerPoint oder LibreOffice")
	case kindOpenDoc:
		if darwinAppExists("LibreOffice") {
			return "LibreOffice", ""
		}
		return "", ""
	default:
		return "", ""
	}
}

func iworkOfficeWarning(iwork, need string) string {
	return "Diese Office-Datei würde in " + iwork + " geöffnet, das sie nur importiert — " +
		"Speichern erzeugt dann eine ." + strings.ToLower(iwork) +
		"-Datei, nicht das Original am gleichen Pfad. Bitte " + need +
		" installieren, dann öffnet Heimdall die Datei dort zur Bearbeitung."
}
