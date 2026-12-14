package muninn

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"heimdall/internal/storage"
)

type searchToken struct {
	field string // "", "type", "tag", "path"
	value string // folded; may contain * and ?
}

func parseSearchTokens(q string) []searchToken {
	tokens, _ := parseSearchTokensArchived(q)
	return tokens
}

func parseSearchTokensArchived(q string) ([]searchToken, ArchivedMode) {
	parts := strings.Fields(q)
	out := make([]searchToken, 0, len(parts))
	mode := ArchivedExclude
	for _, p := range parts {
		raw := strings.TrimSpace(p)
		if raw == "" {
			continue
		}
		lower := strings.ToLower(raw)
		tok := searchToken{value: foldKeepWildcards(raw)}
		if i := strings.IndexByte(lower, ':'); i > 0 {
			field := lower[:i]
			val := strings.TrimSpace(raw[i+1:])
			switch field {
			case "type", "tag", "path":
				if val != "" {
					tok.field = field
					tok.value = foldKeepWildcards(val)
				}
			case "archived":
				mode = parseArchivedToken(val)
				continue
			}
		}
		if tok.value == "" || tok.value == "*" || tok.value == "?" {
			continue
		}
		out = append(out, tok)
	}
	return out, mode
}

func parseArchivedToken(val string) ArchivedMode {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "1", "yes", "true", "only":
		return ArchivedOnly
	case "all", "any", "include":
		return ArchivedInclude
	default:
		return ArchivedExclude
	}
}

func hasWildcard(v string) bool {
	return strings.ContainsAny(v, "*?")
}

// isPrefixWildcard is a trailing-only * with no other wildcards (FTS5-friendly).
func isPrefixWildcard(v string) bool {
	if !strings.HasSuffix(v, "*") || strings.Count(v, "*") != 1 || strings.Contains(v, "?") {
		return false
	}
	base := strings.TrimSuffix(v, "*")
	if base == "" {
		return false
	}
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			continue
		}
		return false
	}
	return true
}

func buildFTSQuery(tokens []searchToken) (string, error) {
	parts := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		if hasWildcard(tok.value) && !isPrefixWildcard(tok.value) {
			continue // handled via LIKE
		}
		term := ftsTerm(tok.value)
		switch tok.field {
		case "type":
			parts = append(parts, "doc_type:"+term)
		case "tag":
			parts = append(parts, "tags:"+term)
		case "path":
			parts = append(parts, "(path:"+term+" OR file_name:"+term+")")
		default:
			parts = append(parts, term)
		}
	}
	if len(parts) == 0 {
		return "", errEmptyQuery
	}
	return strings.Join(parts, " AND "), nil
}

func ftsTerm(value string) string {
	if isPrefixWildcard(value) {
		base := strings.TrimSuffix(value, "*")
		return base + "*"
	}
	return escapeFTS(value)
}

func likePattern(value string) string {
	var b strings.Builder
	b.Grow(len(value) + 2)
	for _, r := range value {
		switch r {
		case '*':
			b.WriteByte('%')
		case '?':
			b.WriteByte('_')
		case '%', '_':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	pat := b.String()
	// Substring semantics unless user already anchored with * at ends.
	if !strings.HasPrefix(value, "*") && !strings.HasPrefix(pat, "%") {
		pat = "%" + pat
	}
	if !strings.HasSuffix(value, "*") && !strings.HasSuffix(pat, "%") {
		pat = pat + "%"
	}
	return pat
}

func likeTokens(tokens []searchToken) []searchToken {
	out := make([]searchToken, 0)
	for _, tok := range tokens {
		if hasWildcard(tok.value) && !isPrefixWildcard(tok.value) {
			out = append(out, tok)
		}
	}
	return out
}

func ftsTokens(tokens []searchToken) []searchToken {
	out := make([]searchToken, 0, len(tokens))
	for _, tok := range tokens {
		if !hasWildcard(tok.value) || isPrefixWildcard(tok.value) {
			out = append(out, tok)
		}
	}
	return out
}

var errEmptyQuery = errString("empty query")

type errString string

func (e errString) Error() string { return string(e) }

func matchFields(doc *storage.Document, tokens []searchToken) []string {
	matched := map[string]struct{}{}
	for _, tok := range tokens {
		for _, f := range fieldsMatching(doc, tok) {
			matched[f] = struct{}{}
		}
	}
	out := make([]string, 0, len(matched))
	for f := range matched {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

func tokenMatches(hay, pattern string) bool {
	hay = fold(hay)
	if pattern == "" {
		return false
	}
	if !hasWildcard(pattern) {
		return strings.Contains(hay, pattern)
	}
	re, err := globToRegexp(pattern)
	if err != nil {
		return strings.Contains(hay, strings.Trim(pattern, "*?"))
	}
	return re.MatchString(hay)
}

func globToRegexp(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("(?is)")
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	return regexp.Compile(b.String())
}

func fieldsMatching(doc *storage.Document, tok searchToken) []string {
	match := func(text string) bool {
		return tokenMatches(text, tok.value)
	}
	switch tok.field {
	case "type":
		if match(doc.DocType) {
			return []string{"doc_type"}
		}
		return nil
	case "tag":
		for _, tag := range doc.Tags {
			if match(tag) {
				return []string{"tags"}
			}
		}
		return nil
	case "path":
		if match(doc.RelativePath) || match(doc.FileName) {
			return []string{"path"}
		}
		return nil
	}

	var out []string
	add := func(name, text string) {
		if match(text) {
			out = append(out, name)
		}
	}
	add("title", doc.Title)
	add("file_name", doc.FileName)
	add("path", doc.RelativePath)
	add("doc_type", doc.DocType)
	for _, tag := range doc.Tags {
		add("tags", tag)
	}
	add("summary", doc.Summary)
	for k, v := range doc.Extracted {
		add("extracted", k)
		add("extracted", v)
	}
	if doc.Analysis != nil {
		add("title", doc.Analysis.Title)
		add("doc_type", doc.Analysis.DocType)
		add("summary", doc.Analysis.Summary)
		add("full_text", doc.Analysis.FullText)
		for _, tag := range doc.Analysis.Tags {
			add("tags", tag)
		}
		for k, v := range doc.Analysis.Extracted {
			add("extracted", k)
			add("extracted", v)
		}
	}
	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(out))
	for _, f := range out {
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		uniq = append(uniq, f)
	}
	return uniq
}

// foldKeepWildcards lowercases/umlaut-folds but preserves * and ?.
func foldKeepWildcards(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'ä':
			b.WriteString("ae")
		case 'ö':
			b.WriteString("oe")
		case 'ü':
			b.WriteString("ue")
		case 'ß':
			b.WriteString("ss")
		case '*', '?':
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
