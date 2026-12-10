package huginn

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

var (
	tessOnce sync.Once
	tessOK   bool
	tessLang string
)

func tesseractAvailable() (lang string, ok bool) {
	tessOnce.Do(func() {
		if _, err := exec.LookPath("tesseract"); err != nil {
			return
		}
		out, err := exec.Command("tesseract", "--list-langs").CombinedOutput()
		if err != nil {
			return
		}
		langs := map[string]bool{}
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "List of") {
				continue
			}
			langs[line] = true
		}
		switch {
		case langs["deu"] && langs["eng"]:
			tessLang = "deu+eng"
		case langs["deu"]:
			tessLang = "deu"
		case langs["eng"]:
			tessLang = "eng"
		default:
			tessLang = "eng"
		}
		tessOK = true
	})
	return tessLang, tessOK
}

// ocrImageFile runs Tesseract on a local image path.
func ocrImageFile(path string) (string, error) {
	lang, ok := tesseractAvailable()
	if !ok {
		return "", fmt.Errorf("tesseract not available")
	}
	// PSM 4: single column of variable-size text — better for certificates/apostilles
	// than sparse uniform-block PSM 6 on noisy scans.
	cmd := exec.Command("tesseract", path, "stdout", "-l", lang, "--psm", "4", "--dpi", "300")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract: %w (%s)", err, truncate(stderr.String(), 200))
	}
	return cleanupOCRText(stdout.String()), nil
}

func cleanupOCRText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	var prev string
	repeat := 0
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Warning:") || strings.HasPrefix(trimmed, "Tesseract") {
			continue
		}
		if trimmed == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			prev = ""
			repeat = 0
			continue
		}
		if trimmed == prev {
			repeat++
			if repeat >= 2 {
				continue // collapse "Apostil" spam
			}
		} else {
			prev = trimmed
			repeat = 0
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
