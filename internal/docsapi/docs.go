package docsapi

import (
	"io/fs"
	"strings"
)

// Guide describes one embedded user guide.
type Guide struct {
	Lang     string `json:"lang"`
	Path     string `json:"path"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
}

var guideFiles = map[string]string{
	"en": "en/USER_GUIDE.md",
	"de": "de/BENUTZERHANDBUCH.md",
}

// NormalizeLang maps UI/browser locales onto an available guide language.
func NormalizeLang(lang string) string {
	s := strings.ToLower(strings.TrimSpace(lang))
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	if _, ok := guideFiles[s]; ok {
		return s
	}
	return "en"
}

// List returns available guide locales.
func List() []map[string]string {
	out := make([]map[string]string, 0, len(guideFiles))
	for lang, path := range guideFiles {
		out = append(out, map[string]string{
			"lang":  lang,
			"path":  path,
			"title": titleFor(lang),
		})
	}
	return out
}

// Load reads a guide from the embedded docs filesystem.
func Load(docsFS fs.FS, lang string) (*Guide, error) {
	lang = NormalizeLang(lang)
	path := guideFiles[lang]
	raw, err := fs.ReadFile(docsFS, path)
	if err != nil {
		return nil, err
	}
	return &Guide{
		Lang:     lang,
		Path:     path,
		Title:    titleFor(lang),
		Markdown: string(raw),
	}, nil
}

func titleFor(lang string) string {
	switch lang {
	case "de":
		return "Benutzerhandbuch"
	default:
		return "User guide"
	}
}
