package huginn

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"heimdall/internal/extract"
	"heimdall/internal/storage"
)

type mediaPayload struct {
	Kind         string // image | text
	Text         string
	ImagesBase64 []string
	MIMETypes    []string
	Source       string // pdf-text | pdf-ocr | pdf-vision | image | image-ocr | text | docx | …
}

// maxClassifyTextBytes caps prompt body size for Ollama classification.
// Large spreadsheets/OCR dumps otherwise exceed vision-model context and hit
// client timeouts while awaiting headers.
const maxClassifyTextBytes = 12_000

func truncateForClassify(text string) (string, bool) {
	if len(text) <= maxClassifyTextBytes {
		return text, false
	}
	return text[:maxClassifyTextBytes] + "\n…[truncated for classification]", true
}

func loadMedia(path string, maxPages int, cachedText, cachedSource string) (*mediaPayload, error) {
	ext := strings.ToLower(filepath.Ext(path))
	useCache := strings.TrimSpace(cachedText) != ""
	// Older sidecars stored raw RFC822 for .eml. Re-extract those so analysis
	// sees headers and decoded body text instead of transport noise.
	if useCache && ext == ".eml" && cachedSource != "eml" {
		useCache = false
	}
	if useCache {
		src := cachedSource
		if src == "" {
			src = "plain_text"
		}
		return &mediaPayload{Kind: "text", Text: cachedText, Source: src}, nil
	}

	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".tif", ".tiff":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if text, err := ocrImageFile(path); err == nil && usablePDFText(text) {
			return &mediaPayload{Kind: "text", Text: text, Source: "image-ocr"}, nil
		}
		mime := "image/png"
		switch ext {
		case ".jpg", ".jpeg":
			mime = "image/jpeg"
		case ".gif":
			mime = "image/gif"
		case ".webp":
			mime = "image/webp"
		case ".tif", ".tiff":
			mime = "image/tiff"
		}
		return &mediaPayload{
			Kind:         "image",
			ImagesBase64: []string{base64.StdEncoding.EncodeToString(b)},
			MIMETypes:    []string{mime},
			Source:       "image",
		}, nil

	case ".txt", ".md", ".csv":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		text := string(b)
		if len(text) > 80_000 {
			text = text[:80_000] + "\n…[truncated]"
		}
		return &mediaPayload{Kind: "text", Text: text, Source: "text"}, nil

	case ".eml":
		source, text, err := extract.FileText(path)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("no extractable text in %s", filepath.Base(path))
		}
		return &mediaPayload{Kind: "text", Text: text, Source: source}, nil

	case ".pdf":
		if text, ok := extractPDFText(path); ok {
			return &mediaPayload{Kind: "text", Text: text, Source: "pdf-text"}, nil
		}
		pageFiles, cleanup, err := renderPDFPageFiles(path, maxPages)
		if err != nil {
			return nil, err
		}
		defer cleanup()
		if len(pageFiles) == 0 {
			return nil, fmt.Errorf("pdf produced no pages")
		}

		// Prefer classical OCR for scans (much more reliable than vision LLMs).
		if _, ok := tesseractAvailable(); ok {
			combined, err := ocrPageFiles(pageFiles)
			if err == nil && usablePDFText(combined) {
				if len(combined) > 80_000 {
					combined = combined[:80_000] + "\n…[truncated]"
				}
				return &mediaPayload{Kind: "text", Text: combined, Source: "pdf-ocr"}, nil
			}
		}

		images := make([]string, 0, len(pageFiles))
		mimes := make([]string, 0, len(pageFiles))
		for _, pf := range pageFiles {
			b, err := os.ReadFile(pf)
			if err != nil {
				return nil, err
			}
			images = append(images, base64.StdEncoding.EncodeToString(b))
			mimes = append(mimes, "image/png")
		}
		return &mediaPayload{
			Kind:         "image",
			ImagesBase64: images,
			MIMETypes:    mimes,
			Source:       "pdf-vision",
		}, nil

	default:
		if extract.Supports(path) {
			source, text, err := extract.FileText(path)
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(text) == "" {
				return nil, fmt.Errorf("no extractable text in %s", filepath.Base(path))
			}
			return &mediaPayload{Kind: "text", Text: text, Source: source}, nil
		}
		if storage.IsOfficeBinary(path) {
			return nil, fmt.Errorf("office document %s is ingested; text extraction for this format is not available yet", ext)
		}
		if !storage.IsSupportedDocument(path) {
			return nil, fmt.Errorf("unsupported media type: %s", ext)
		}
		return nil, fmt.Errorf("no analyzer path for media type: %s", ext)
	}
}

// extractPDFText uses pdftotext when available. Returns false when the PDF
// looks like a scan (too little extractable text).
func extractPDFText(path string) (string, bool) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", false
	}
	cmd := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", path, "-")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", false
	}
	text := strings.TrimSpace(string(out))
	if usablePDFText(text) {
		if len(text) > 80_000 {
			text = text[:80_000] + "\n…[truncated]"
		}
		return text, true
	}
	return "", false
}

func usablePDFText(text string) bool {
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
			if letters >= 40 {
				return true
			}
		}
	}
	return false
}

// renderPDFPageFiles renders PDF pages to PNG files.
// Caller must invoke cleanup when done.
func renderPDFPageFiles(path string, maxPages int) (files []string, cleanup func(), err error) {
	if maxPages <= 0 {
		maxPages = 5
	}
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return nil, nil, fmt.Errorf("PDF analysis requires pdftoppm (poppler); install it or convert pages to images")
	}

	tmp, err := os.MkdirTemp("", "heimdall-pdf-*")
	if err != nil {
		return nil, nil, err
	}
	cleanup = func() { _ = os.RemoveAll(tmp) }

	prefix := filepath.Join(tmp, "page")
	// Bound longest edge for OCR speed; 1800px is enough for Tesseract on scans.
	const maxEdgePx = 1800
	cmd := exec.Command(
		"pdftoppm",
		"-png",
		"-f", "1",
		"-l", fmt.Sprintf("%d", maxPages),
		"-scale-to", fmt.Sprintf("%d", maxEdgePx),
		path,
		prefix,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("pdftoppm: %w (%s)", err, truncate(string(out), 300))
	}

	entries, err := filepath.Glob(prefix + "*.png")
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	if len(entries) == 0 {
		cleanup()
		return nil, nil, fmt.Errorf("pdftoppm produced no png files")
	}
	sort.Strings(entries)
	return entries, cleanup, nil
}
