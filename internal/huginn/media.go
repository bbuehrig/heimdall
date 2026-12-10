package huginn

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"heimdall/internal/storage"
)

type mediaPayload struct {
	Kind         string // image | text
	Text         string
	ImagesBase64 []string
	MIMETypes    []string
}

func loadMedia(path string, maxPages int) (*mediaPayload, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".tif", ".tiff":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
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
		}, nil

	case ".txt", ".md", ".csv", ".eml":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		// cap very large text inputs
		text := string(b)
		if len(text) > 80_000 {
			text = text[:80_000] + "\n…[truncated]"
		}
		return &mediaPayload{Kind: "text", Text: text}, nil

	case ".pdf":
		images, err := renderPDFPages(path, maxPages)
		if err != nil {
			return nil, err
		}
		if len(images) == 0 {
			return nil, fmt.Errorf("pdf produced no pages")
		}
		mimes := make([]string, len(images))
		for i := range mimes {
			mimes[i] = "image/png"
		}
		return &mediaPayload{
			Kind:         "image",
			ImagesBase64: images,
			MIMETypes:    mimes,
		}, nil

	default:
		if storage.IsOfficeBinary(path) {
			return nil, fmt.Errorf("office document %s is ingested; text/vision extraction for this format is not available yet", ext)
		}
		if !storage.IsSupportedDocument(path) {
			return nil, fmt.Errorf("unsupported media type: %s", ext)
		}
		return nil, fmt.Errorf("no analyzer path for media type: %s", ext)
	}
}

// renderPDFPages uses pdftoppm (poppler) when available.
func renderPDFPages(path string, maxPages int) ([]string, error) {
	if maxPages <= 0 {
		maxPages = 5
	}
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return nil, fmt.Errorf("PDF analysis requires pdftoppm (poppler); install it or convert pages to images")
	}

	tmp, err := os.MkdirTemp("", "heimdall-pdf-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	prefix := filepath.Join(tmp, "page")
	cmd := exec.Command("pdftoppm", "-png", "-f", "1", "-l", fmt.Sprintf("%d", maxPages), "-r", "150", path, prefix)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("pdftoppm: %w (%s)", err, truncate(string(out), 300))
	}

	entries, err := filepath.Glob(prefix + "*.png")
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("pdftoppm produced no png files")
	}

	images := make([]string, 0, len(entries))
	for _, e := range entries {
		b, err := os.ReadFile(e)
		if err != nil {
			return nil, err
		}
		images = append(images, base64.StdEncoding.EncodeToString(b))
	}
	return images, nil
}
