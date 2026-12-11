package extract

import (
	"archive/zip"
	"encoding/xml"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

const maxTextBytes = maxOfficeTextBytes

// OfficeText extracts plain text from common office formats.
// Returns source label (e.g. "docx", "odt", "xlsx") and text.
func OfficeText(path string) (source, text string, err error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".docx", ".docm", ".dotx":
		text, err = extractZIPNamed(path, []string{"word/document.xml"}, collectOOXMLText)
		source = "docx"
	case ".xlsx", ".xlsm", ".xltx":
		text, err = extractXLSX(path)
		source = "xlsx"
	case ".pptx", ".pptm", ".potx", ".ppsx":
		text, err = extractPPTX(path)
		source = "pptx"
	case ".odt", ".ott", ".odm", ".ods", ".ots", ".odp", ".otp", ".odg", ".otg":
		text, err = extractZIPNamed(path, []string{"content.xml"}, collectODFText)
		source = strings.TrimPrefix(ext, ".")
	case ".fodt", ".fods", ".fodp":
		text, err = extractFlatXML(path, collectODFText)
		source = strings.TrimPrefix(ext, ".")
	case ".rtf":
		text, err = extractRTF(path)
		source = "rtf"
	case ".pages", ".numbers", ".key":
		text, err = extractIWork(path)
		source = "iwork"
	case ".doc", ".dot", ".xls", ".xlt", ".ppt", ".pot", ".pps":
		text, err = extractLegacyOffice(path)
		source = "legacy-tools"
	default:
		return "", "", fmt.Errorf("unsupported office type: %s", ext)
	}
	if err != nil {
		return source, "", err
	}
	text = cleanupExtracted(text)
	if !usableText(text) {
		return source, "", fmt.Errorf("little or no extractable text in %s", filepath.Base(path))
	}
	if len(text) > maxTextBytes {
		text = text[:maxTextBytes] + "\n…[truncated]"
	}
	return source, text, nil
}

// Supports reports whether OfficeText handles this path extension.
func Supports(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx", ".docm", ".dotx",
		".xlsx", ".xlsm", ".xltx",
		".pptx", ".pptm", ".potx", ".ppsx",
		".odt", ".ott", ".odm", ".ods", ".ots", ".odp", ".otp", ".odg", ".otg",
		".fodt", ".fods", ".fodp",
		".rtf",
		".pages", ".numbers", ".key",
		".doc", ".dot", ".xls", ".xlt", ".ppt", ".pot", ".pps":
		return true
	default:
		return false
	}
}

func usableText(text string) bool {
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
			if letters >= 20 {
				return true
			}
		}
	}
	return false
}

func cleanupExtracted(s string) string {
	s = strings.ReplaceAll(s, "\u0000", "")
	s = regexp.MustCompile(`[ \t]+\n`).ReplaceAllString(s, "\n")
	s = regexp.MustCompile(`\n{3,}`).ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func extractZIPNamed(path string, names []string, collect func([]byte) string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	want := map[string]struct{}{}
	for _, n := range names {
		want[n] = struct{}{}
	}
	var parts []string
	for _, f := range zr.File {
		if _, ok := want[f.Name]; !ok {
			continue
		}
		raw, err := readZipFile(f, 8<<20)
		if err != nil {
			return "", err
		}
		parts = append(parts, collect(raw))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("zip missing %v", names)
	}
	return strings.Join(parts, "\n"), nil
}

func extractFlatXML(path string, collect func([]byte) string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(raw) > 8<<20 {
		raw = raw[:8<<20]
	}
	return collect(raw), nil
}

func extractXLSX(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	var shared []string
	files := map[string]*zip.File{}
	var sheetNames []string
	for _, f := range zr.File {
		files[f.Name] = f
		if f.Name == "xl/sharedStrings.xml" {
			raw, err := readZipFile(f, 8<<20)
			if err != nil {
				return "", err
			}
			shared = parseSharedStrings(raw)
		}
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
			sheetNames = append(sheetNames, f.Name)
		}
	}
	sort.Strings(sheetNames)
	var parts []string
	for _, name := range sheetNames {
		f := files[name]
		if f == nil {
			continue
		}
		raw, err := readZipFile(f, 8<<20)
		if err != nil {
			continue
		}
		cells := parseSheetCells(raw, shared)
		if strings.TrimSpace(cells) != "" {
			parts = append(parts, cells)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("xlsx has no cell text")
	}
	return strings.Join(parts, "\n"), nil
}

func readZipFile(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, limit))
}

func parseSharedStrings(raw []byte) []string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var out []string
	var b strings.Builder
	var inSI, inT bool
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				b.Reset()
			case "t":
				if inSI {
					inT = true
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "si":
				inSI = false
				out = append(out, b.String())
			}
		case xml.CharData:
			if inT {
				b.Write(t)
			}
		}
	}
	return out
}

func parseSheetCells(raw []byte, shared []string) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var b strings.Builder
	var cellType string
	var inV bool
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "c":
				cellType = ""
				for _, a := range t.Attr {
					if a.Name.Local == "t" {
						cellType = a.Value
					}
				}
			case "v", "t":
				inV = true
			case "row":
				if b.Len() > 0 {
					b.WriteByte('\n')
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "t":
				inV = false
			case "c":
				b.WriteByte('\t')
			}
		case xml.CharData:
			if !inV {
				continue
			}
			val := string(t)
			if cellType == "s" {
				idx := atoiSafe(val)
				if idx >= 0 && idx < len(shared) {
					val = shared[idx]
				}
			}
			b.WriteString(val)
		}
	}
	return b.String()
}

func atoiSafe(s string) int {
	n := 0
	if s == "" {
		return -1
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func extractPPTX(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	var slides []string
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			slides = append(slides, f.Name)
		}
	}
	sort.Strings(slides)
	if len(slides) == 0 {
		return "", fmt.Errorf("pptx has no slides")
	}
	var parts []string
	for i, name := range slides {
		f := files[name]
		if f == nil {
			continue
		}
		raw, err := readZipFile(f, 4<<20)
		if err != nil {
			continue
		}
		text := strings.TrimSpace(collectOOXMLText(raw))
		if text == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("--- slide %d ---\n%s", i+1, text))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("pptx has no slide text")
	}
	return strings.Join(parts, "\n\n"), nil
}

func extractRTF(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(raw) > 4<<20 {
		raw = raw[:4<<20]
	}
	return stripRTF(string(raw)), nil
}

func stripRTF(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		switch s[i] {
		case '{', '}':
			i++
		case '\\':
			i++
			if i >= len(s) {
				break
			}
			if s[i] == '\'' && i+2 < len(s) {
				i += 3
				continue
			}
			if s[i] == '\\' || s[i] == '{' || s[i] == '}' {
				b.WriteByte(s[i])
				i++
				continue
			}
			for i < len(s) && ((s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z')) {
				i++
			}
			if i < len(s) && (s[i] == '-' || (s[i] >= '0' && s[i] <= '9')) {
				if s[i] == '-' {
					i++
				}
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					i++
				}
			}
			if i < len(s) && s[i] == ' ' {
				i++
			}
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

func extractIWork(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("iWork package not a zip archive: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base != "preview.pdf" && !strings.HasSuffix(base, "preview.pdf") {
			continue
		}
		tmp, err := os.CreateTemp("", "heimdall-iwork-*.pdf")
		if err != nil {
			return "", err
		}
		tmpName := tmp.Name()
		rc, err := f.Open()
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return "", err
		}
		_, copyErr := io.Copy(tmp, io.LimitReader(rc, 32<<20))
		_ = rc.Close()
		_ = tmp.Close()
		if copyErr != nil {
			_ = os.Remove(tmpName)
			return "", copyErr
		}
		defer os.Remove(tmpName)
		if _, err := exec.LookPath("pdftotext"); err != nil {
			return "", fmt.Errorf("iWork preview.pdf found but pdftotext missing")
		}
		cmd := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", tmpName, "-")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("pdftotext preview: %w", err)
		}
		return string(out), nil
	}
	return "", fmt.Errorf("iWork package has no Preview.pdf; convert to PDF/DOCX for analysis")
}

func extractLegacyOffice(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	type cand struct {
		bin  string
		args []string
	}
	var candidates []cand
	switch ext {
	case ".doc", ".dot":
		candidates = []cand{
			{bin: "antiword", args: []string{path}},
			{bin: "catdoc", args: []string{path}},
			{bin: "soffice"},
		}
	case ".xls", ".xlt":
		candidates = []cand{
			{bin: "xls2csv", args: []string{path}},
			{bin: "soffice"},
		}
	case ".ppt", ".pot", ".pps":
		candidates = []cand{
			{bin: "catppt", args: []string{path}},
			{bin: "soffice"},
		}
	}
	var lastErr error
	for _, c := range candidates {
		if _, err := exec.LookPath(c.bin); err != nil {
			continue
		}
		if c.bin == "soffice" {
			text, err := sofficeToText(path)
			if err != nil {
				lastErr = err
				continue
			}
			return text, nil
		}
		cmd := exec.Command(c.bin, c.args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			lastErr = fmt.Errorf("%s: %w (%s)", c.bin, err, truncate(string(out), 200))
			continue
		}
		return string(out), nil
	}
	if lastErr != nil {
		return "", fmt.Errorf("legacy office extraction failed: %w", lastErr)
	}
	return "", fmt.Errorf("legacy %s needs antiword/catdoc/xls2csv/catppt or LibreOffice (soffice)", ext)
}

func sofficeToText(path string) (string, error) {
	dir, err := os.MkdirTemp("", "heimdall-soffice-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	cmd := exec.Command("soffice", "--headless", "--convert-to", "txt:Text", "--outdir", dir, path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("soffice: %w (%s)", err, truncate(string(out), 200))
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	if len(matches) == 0 {
		return "", fmt.Errorf("soffice produced no txt")
	}
	b, err := os.ReadFile(matches[0])
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
