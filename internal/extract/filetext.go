package extract

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	maxOfficeTextBytes = 80_000
	maxPlainFileBytes  = 256 << 10 // 256 KiB for txt/csv/md
)

// FileText extracts cheap plain text for indexing/search without OCR.
// PDFs use pdftotext when available; scans return ("", "", err/empty).
func FileText(path string) (source, text string, err error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".eml":
		text, err := EMLText(path)
		if err != nil {
			return "", "", err
		}
		return "eml", text, nil

	case ".txt", ".md", ".csv", ".log":
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", "", err
		}
		if len(raw) > maxPlainFileBytes {
			raw = raw[:maxPlainFileBytes]
			text = string(raw) + "\n…[truncated]"
		} else {
			text = string(raw)
		}
		return "text", strings.TrimSpace(text), nil

	case ".pdf":
		text, ok := pdfEmbeddedText(path)
		if !ok {
			return "pdf", "", nil
		}
		return "pdf-text", text, nil
	}

	if Supports(path) {
		return OfficeText(path)
	}
	return "", "", nil
}

func pdfEmbeddedText(path string) (string, bool) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", false
	}
	cmd := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", path, "-")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", false
	}
	text := strings.TrimSpace(string(out))
	if !usableLetters(text, 40) {
		return "", false
	}
	if len(text) > maxOfficeTextBytes {
		text = text[:maxOfficeTextBytes] + "\n…[truncated]"
	}
	return text, true
}

func usableLetters(text string, min int) bool {
	n := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			n++
			if n >= min {
				return true
			}
		}
	}
	return false
}
