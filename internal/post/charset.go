package post

import (
	"mime"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/ianaindex"
)

var htmlCharsetMetaRE = regexp.MustCompile(`(?is)(charset\s*=\s*["']?)([a-z0-9_\-:]+)`)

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

func charsetEncoding(name string) encoding.Encoding {
	if enc, err := htmlindex.Get(name); err == nil && enc != nil {
		return enc
	}
	if enc, err := ianaindex.MIME.Encoding(name); err == nil && enc != nil {
		return enc
	}
	return nil
}

func decodeTextPart(data []byte, mediaType string, params map[string]string) string {
	charset := ""
	if params != nil {
		charset = params["charset"]
	}
	if charset == "" {
		if _, p, err := mime.ParseMediaType(mediaType); err == nil {
			charset = p["charset"]
		}
	}
	text := decodeCharset(data, charset)
	lowerType := strings.ToLower(mediaType)
	if strings.HasPrefix(lowerType, "text/html") || strings.Contains(strings.ToLower(text), "<html") {
		return normalizeHTMLCharset(text)
	}
	return text
}

// normalizeHTMLCharset rewrites declared charsets to utf-8 after decoding.
func normalizeHTMLCharset(html string) string {
	return htmlCharsetMetaRE.ReplaceAllStringFunc(html, func(m string) string {
		parts := htmlCharsetMetaRE.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		return parts[1] + "utf-8"
	})
}
