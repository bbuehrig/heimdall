package extract

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/ianaindex"
)

var (
	htmlTagRE         = regexp.MustCompile(`(?is)<script[\s\S]*?</script>|<style[\s\S]*?</style>|<[^>]+>`)
	htmlSpaceRE       = regexp.MustCompile(`[ \t\x0b\f\r]+`)
	htmlCharsetMetaRE = regexp.MustCompile(`(?is)(charset\s*=\s*["']?)([a-z0-9_\-:]+)`)
)

// EMLText turns a raw RFC822 message into readable headers, body, and attachment names.
// Search and HUGINN should not classify transport headers or base64 payloads.
func EMLText(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return EMLBytes(raw)
}

// EMLBytes parses raw message bytes into analysis text.
func EMLBytes(raw []byte) (string, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	writeHeader := func(label, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		fmt.Fprintf(&b, "%s: %s\n", label, value)
	}
	writeHeader("From", decodeHeader(msg.Header.Get("From")))
	writeHeader("To", decodeHeader(msg.Header.Get("To")))
	writeHeader("Cc", decodeHeader(msg.Header.Get("Cc")))
	if t, err := msg.Header.Date(); err == nil && !t.IsZero() {
		writeHeader("Date", t.UTC().Format("2006-01-02"))
	} else {
		writeHeader("Date", decodeHeader(msg.Header.Get("Date")))
	}
	writeHeader("Subject", decodeHeader(msg.Header.Get("Subject")))

	mediaType, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	body, _ := io.ReadAll(msg.Body)
	body = decodeTransfer(msg.Header.Get("Content-Transfer-Encoding"), body)

	var plain, html string
	var atts []string
	if strings.HasPrefix(strings.ToLower(mediaType), "multipart/") {
		plain, html, atts = parseEMLMultipart(body, params["boundary"])
	} else if strings.HasPrefix(strings.ToLower(mediaType), "text/html") {
		html = decodeTextPart(body, mediaType, params)
	} else if mediaType == "" || strings.HasPrefix(strings.ToLower(mediaType), "text/") {
		plain = decodeTextPart(body, firstNonEmpty(mediaType, "text/plain"), params)
	}
	text := strings.TrimSpace(plain)
	if text == "" {
		text = strings.TrimSpace(stripHTML(html))
	}
	if text != "" {
		b.WriteString("\n")
		b.WriteString(text)
		b.WriteString("\n")
	}
	if len(atts) > 0 {
		b.WriteString("\nAttachments:\n")
		for _, name := range atts {
			fmt.Fprintf(&b, "- %s\n", name)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "", fmt.Errorf("empty eml")
	}
	if len(out) > maxPlainFileBytes {
		out = out[:maxPlainFileBytes] + "\n…[truncated]"
	}
	return out, nil
}

func parseEMLMultipart(body []byte, boundary string) (plain, html string, atts []string) {
	if boundary == "" {
		return string(body), "", nil
	}
	r := multipart.NewReader(bytes.NewReader(body), boundary)
	var plains, htmls []string
	for {
		part, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		data, _ := io.ReadAll(part)
		data = decodeTransfer(part.Header.Get("Content-Transfer-Encoding"), data)
		mediaType, params, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		disp, dispParams, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		filename := firstNonEmpty(dispParams["filename"], params["name"])
		filename = decodeHeader(filename)
		mediaType = strings.ToLower(mediaType)
		if strings.HasPrefix(mediaType, "multipart/") {
			nestedPlain, nestedHTML, nestedAtts := parseEMLMultipart(data, params["boundary"])
			if nestedPlain != "" {
				plains = append(plains, nestedPlain)
			}
			if nestedHTML != "" {
				htmls = append(htmls, nestedHTML)
			}
			atts = append(atts, nestedAtts...)
			continue
		}
		if filename != "" || strings.EqualFold(disp, "attachment") {
			if filename == "" {
				filename = "attachment"
			}
			atts = append(atts, filename)
			continue
		}
		switch {
		case strings.HasPrefix(mediaType, "text/html"):
			htmls = append(htmls, decodeTextPart(data, mediaType, params))
		case mediaType == "" || strings.HasPrefix(mediaType, "text/"):
			plains = append(plains, decodeTextPart(data, firstNonEmpty(mediaType, "text/plain"), params))
		}
	}
	return strings.Join(plains, "\n"), strings.Join(htmls, "\n"), atts
}

func decodeTransfer(enc string, data []byte) []byte {
	switch strings.ToLower(strings.TrimSpace(enc)) {
	case "base64":
		cleaned := bytes.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, data)
		out, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(cleaned)))
		if err == nil {
			return out
		}
	case "quoted-printable":
		out, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(data)))
		if err == nil {
			return out
		}
	}
	return data
}

func decodeHeader(s string) string {
	dec := mime.WordDecoder{CharsetReader: charsetReader}
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(out)
}

func decodeTextPart(data []byte, mediaType string, params map[string]string) string {
	charset := ""
	if params != nil {
		charset = params["charset"]
	}
	if charset == "" && strings.Contains(strings.ToLower(mediaType), "html") {
		if m := htmlCharsetMetaRE.FindSubmatch(data); len(m) == 3 {
			charset = string(m[2])
		}
	}
	return decodeCharset(data, charset)
}

func decodeCharset(data []byte, charsetName string) string {
	if len(data) == 0 {
		return ""
	}
	name := strings.TrimSpace(strings.ToLower(charsetName))
	name = strings.Trim(name, `"'`)
	if name == "" || name == "utf-8" || name == "utf8" || name == "us-ascii" || name == "ascii" {
		if utf8.Valid(data) {
			return string(data)
		}
		name = "windows-1252"
	}
	enc := charsetEncoding(name)
	if enc == nil {
		if utf8.Valid(data) {
			return string(data)
		}
		enc = charsetEncoding("windows-1252")
	}
	if enc == nil {
		return string(data)
	}
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return string(data)
	}
	return string(out)
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}
	return strings.NewReader(decodeCharset(data, charset)), nil
}

func charsetEncoding(name string) encoding.Encoding {
	if enc, err := ianaindex.MIME.Encoding(name); err == nil && enc != nil {
		return enc
	}
	if enc, err := htmlindex.Get(name); err == nil && enc != nil {
		return enc
	}
	return nil
}

func stripHTML(s string) string {
	s = htmlTagRE.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = htmlSpaceRE.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, " \n", "\n")
	return strings.TrimSpace(s)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
