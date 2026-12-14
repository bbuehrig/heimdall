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
		// Core Latin pair first (product default DE/EN), then fill from installed packs.
		// Cap keeps Tesseract reasonably fast; CJK/Arabic packs help only when installed.
		prefer := []string{
			"deu", "eng",
			"fra", "nld", "spa", "ita", "por",
			"pol", "rus", "ukr", "ces", "hun", "ron",
			"dan", "swe", "tur", "ell",
			"ara", "chi_sim", "jpn", "kor", "hin", "nep",
		}
		const maxLangs = 6
		var picked []string
		seen := map[string]bool{}
		for _, p := range prefer {
			if !langs[p] || seen[p] {
				continue
			}
			seen[p] = true
			picked = append(picked, p)
			if len(picked) >= maxLangs {
				break
			}
		}
		if len(picked) == 0 {
			tessLang = "eng"
		} else {
			tessLang = strings.Join(picked, "+")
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
	// than sparse uniform-block PSM 6 on noisy scans. DPI inferred from PNG.
	cmd := exec.Command("tesseract", path, "stdout", "-l", lang, "--psm", "4")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract: %w (%s)", err, truncate(stderr.String(), 200))
	}
	return cleanupOCRText(stdout.String()), nil
}

// ocrPageFiles OCRs PDF page images in parallel (bounded), preserving order.
func ocrPageFiles(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", fmt.Errorf("no pages")
	}
	if len(paths) == 1 {
		return ocrImageFile(paths[0])
	}

	workers := 3
	if len(paths) < workers {
		workers = len(paths)
	}
	type result struct {
		i    int
		text string
		err  error
	}
	jobs := make(chan int, len(paths))
	out := make(chan result, len(paths))
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				text, err := ocrImageFile(paths[i])
				out <- result{i: i, text: text, err: err}
			}
		}()
	}
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	go func() {
		wg.Wait()
		close(out)
	}()

	parts := make([]string, len(paths))
	for r := range out {
		if r.err != nil {
			return "", r.err
		}
		if len(paths) > 1 {
			parts[r.i] = fmt.Sprintf("--- page %d ---\n%s", r.i+1, r.text)
		} else {
			parts[r.i] = r.text
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n")), nil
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
