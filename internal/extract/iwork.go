package extract

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/golang/snappy"
)

// extractIWork pulls text from Pages/Numbers/Keynote packages.
// Cascade: Preview.pdf → macOS app export to PDF → preview.jpg OCR → IWA strings.
func extractIWork(path string) (text, source string, err error) {
	entries, err := loadIWorkEntries(path)
	if err != nil {
		return "", "", err
	}

	if pdf, ok := iworkEntry(entries, "preview.pdf"); ok {
		if t, e := pdfBytesToText(pdf); e == nil && usableText(t) {
			return t, "iwork-preview-pdf", nil
		}
	}

	if runtime.GOOS == "darwin" {
		if t, e := iworkExportPDFText(path); e == nil && usableText(t) {
			return t, "iwork-export-pdf", nil
		}
	}

	for _, name := range []string{"preview.jpg", "preview-web.jpg", "preview-micro.jpg"} {
		img, ok := iworkEntry(entries, name)
		if !ok {
			continue
		}
		if t, e := ocrImageBytes(img, filepath.Ext(name)); e == nil && usableText(t) {
			return t, "iwork-preview-ocr", nil
		}
	}

	if raw, ok := iworkEntry(entries, "document.iwa"); ok {
		if t := iwaRoughText(raw); usableText(t) {
			return t, "iwork-iwa", nil
		}
	}

	return "", "", fmt.Errorf("iWork package has no extractable text (no Preview.pdf / preview OCR); install Pages/Numbers/Keynote for export or Tesseract for preview.jpg")
}

func loadIWorkEntries(path string) (map[string][]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte)
	if st.IsDir() {
		err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			rel, err := filepath.Rel(path, p)
			if err != nil {
				return err
			}
			base := strings.ToLower(filepath.Base(rel))
			if !iworkWanted(base) {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if len(b) > 40<<20 {
				b = b[:40<<20]
			}
			out[base] = b
			return nil
		})
		return out, err
	}

	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("iWork package not a zip/dir: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := strings.ToLower(filepath.Base(f.Name))
		if !iworkWanted(base) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(rc, 40<<20))
		_ = rc.Close()
		if err != nil {
			continue
		}
		out[base] = b
	}
	return out, nil
}

func iworkWanted(base string) bool {
	switch base {
	case "preview.pdf", "preview.jpg", "preview-web.jpg", "preview-micro.jpg", "document.iwa":
		return true
	default:
		return false
	}
}

func iworkEntry(m map[string][]byte, base string) ([]byte, bool) {
	b, ok := m[strings.ToLower(base)]
	return b, ok && len(b) > 0
}

func pdfBytesToText(pdf []byte) (string, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "heimdall-iwork-*.pdf")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(pdf); err != nil {
		_ = tmp.Close()
		return "", err
	}
	_ = tmp.Close()
	cmd := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", name, "-")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("pdftotext: %w", err)
	}
	return string(out), nil
}

func ocrImageBytes(img []byte, ext string) (string, error) {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return "", err
	}
	if ext == "" {
		ext = ".jpg"
	}
	tmp, err := os.CreateTemp("", "heimdall-iwork-*"+ext)
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(img); err != nil {
		_ = tmp.Close()
		return "", err
	}
	_ = tmp.Close()

	lang := "eng"
	if out, err := exec.Command("tesseract", "--list-langs").CombinedOutput(); err == nil {
		avail := map[string]bool{}
		for _, line := range strings.Split(string(out), "\n") {
			avail[strings.TrimSpace(line)] = true
		}
		var picked []string
		for _, p := range []string{"eng", "deu", "fra", "spa", "chi_sim", "jpn", "kor", "hin", "nep"} {
			if avail[p] {
				picked = append(picked, p)
			}
			if len(picked) >= 3 {
				break
			}
		}
		if len(picked) > 0 {
			lang = strings.Join(picked, "+")
		}
	}
	cmd := exec.Command("tesseract", name, "stdout", "-l", lang, "--psm", "4")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func iworkExportPDFText(path string) (string, error) {
	app := iworkAppForExt(filepath.Ext(path))
	if app == "" || !darwinAppExists(app) {
		return "", fmt.Errorf("no %s.app", app)
	}
	tmp, err := os.CreateTemp("", "heimdall-iwork-export-*.pdf")
	if err != nil {
		return "", err
	}
	outPDF := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(outPDF)
	defer os.Remove(outPDF)

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	script := `
on run argv
  set src to (item 1 of argv)
  set dst to (item 2 of argv)
  set appName to (item 3 of argv)
  tell application appName
    set d to open POSIX file src
    export d to POSIX file dst as PDF
    close d saving no
  end tell
end run
`
	cmd := exec.Command("osascript", "-e", script, "--", abs, outPDF, app)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("export via %s: %w (%s)", app, err, strings.TrimSpace(string(out)))
	}
	b, err := os.ReadFile(outPDF)
	if err != nil {
		return "", err
	}
	return pdfBytesToText(b)
}

func iworkAppForExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".pages":
		return "Pages"
	case ".numbers":
		return "Numbers"
	case ".key":
		return "Keynote"
	default:
		return ""
	}
}

func darwinAppExists(name string) bool {
	for _, root := range []string{"/Applications", filepath.Join(os.Getenv("HOME"), "Applications")} {
		if st, err := os.Stat(filepath.Join(root, name+".app")); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

// iwaRoughText decompresses Snappy IWA chunks and collects printable protobuf strings.
func iwaRoughText(raw []byte) string {
	decoded := decodeIWASnappy(raw)
	if len(decoded) == 0 {
		decoded = raw
	}
	var parts []string
	seen := map[string]struct{}{}
	i := 0
	for i < len(decoded)-1 {
		// protobuf wire: key = (field<<3)|wire; wire 2 = length-delimited
		key, n := readUvarint(decoded[i:])
		if n <= 0 {
			i++
			continue
		}
		i += n
		if key&7 != 2 {
			continue
		}
		length, n := readUvarint(decoded[i:])
		if n <= 0 {
			continue
		}
		i += n
		if length <= 0 || int(length) > len(decoded)-i {
			continue
		}
		s := decoded[i : i+int(length)]
		i += int(length)
		if !looksLikeIWAText(s) {
			continue
		}
		t := string(s)
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		parts = append(parts, t)
	}
	return strings.Join(parts, "\n")
}

func decodeIWASnappy(raw []byte) []byte {
	var out bytes.Buffer
	i := 0
	for i+4 <= len(raw) {
		if raw[i] != 0x00 {
			break
		}
		n := int(raw[i+1]) | int(raw[i+2])<<8 | int(raw[i+3])<<16
		i += 4
		if n <= 0 || i+n > len(raw) {
			break
		}
		chunk := raw[i : i+n]
		i += n
		// Raw Snappy block (no framing). Prefer golang/snappy via std-compatible Decode.
		if dec, err := snappy.Decode(nil, chunk); err == nil {
			out.Write(dec)
		} else {
			out.Write(chunk)
		}
	}
	return out.Bytes()
}

func readUvarint(b []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, c := range b {
		if c < 0x80 {
			if i > 9 {
				return 0, -1
			}
			return x | uint64(c)<<s, i + 1
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, -1
}

func looksLikeIWAText(b []byte) bool {
	if len(b) < 24 || len(b) > 20_000 {
		return false
	}
	letters := 0
	for _, c := range b {
		if c == 0 {
			return false
		}
		if c >= 0x20 && c < 0x7f || c >= 0xc0 {
			if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c >= 0xc0 {
				letters++
			}
			continue
		}
		if c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		return false
	}
	return letters >= 20
}
