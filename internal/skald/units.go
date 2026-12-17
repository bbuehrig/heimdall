package skald

import "strings"

// NormalizeUnit maps common labels to UNECE Rec 20 codes used in XRechnung.
func NormalizeUnit(u string) string {
	switch strings.ToLower(strings.TrimSpace(u)) {
	case "", "c62", "pce", "st", "stk", "stück", "stueck", "piece", "pcs":
		return "C62"
	case "hur", "h", "std", "stunde", "stunden", "hour", "hours", "hr":
		return "HUR"
	case "day", "d", "tag", "tage":
		return "DAY"
	case "mon", "month", "monat", "monate":
		return "MON"
	case "ktm", "km", "kilometer":
		return "KTM"
	case "kgm", "kg", "kilogramm", "kilo":
		return "KGM"
	case "grm", "g", "gramm":
		return "GRM"
	case "tne", "t", "tonne", "tonnen":
		return "TNE"
	case "ltr", "l", "liter", "litre":
		return "LTR"
	case "mlt", "ml", "milliliter":
		return "MLT"
	case "mtr", "m", "meter":
		return "MTR"
	case "mtk", "m2", "m²", "qm":
		return "MTK"
	default:
		return strings.ToUpper(strings.TrimSpace(u))
	}
}

// UnitChoices are the units offered in the UI (UNECE code + display label).
func UnitChoices() []struct{ Code, Label string } {
	return []struct{ Code, Label string }{
		{"C62", "Stk."},
		{"HUR", "Std."},
		{"DAY", "Tag"},
		{"MON", "Monat"},
		{"KTM", "km"},
		{"KGM", "kg"},
		{"GRM", "g"},
		{"TNE", "t"},
		{"LTR", "l"},
		{"MLT", "ml"},
		{"MTR", "m"},
		{"MTK", "m²"},
	}
}

// UnitLabel returns the UI/PDF label for a stored UNECE unit code.
func UnitLabel(u string) string {
	code := NormalizeUnit(u)
	for _, c := range UnitChoices() {
		if c.Code == code {
			return c.Label
		}
	}
	if strings.TrimSpace(u) == "" {
		return "Stk."
	}
	return code
}

// UnitChoicesForKind returns typical units for product vs service articles.
func UnitChoicesForKind(kind string) []struct{ Code, Label string } {
	all := UnitChoices()
	switch NormalizeArticleKind(kind) {
	case ArticleKindService:
		out := make([]struct{ Code, Label string }, 0, 4)
		for _, u := range all {
			switch u.Code {
			case "HUR", "DAY", "MON", "C62":
				out = append(out, u)
			}
		}
		return out
	default:
		out := make([]struct{ Code, Label string }, 0, len(all))
		for _, u := range all {
			if u.Code != "HUR" {
				out = append(out, u)
			}
		}
		// products may still use hours rarely — keep Stk first
		return out
	}
}

// NormalizeArticleKind returns product or service.
func NormalizeArticleKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case ArticleKindService, "dienstleistung":
		return ArticleKindService
	default:
		return ArticleKindProduct
	}
}

func isTimeBasedUnit(unit string) bool {
	switch NormalizeUnit(unit) {
	case "HUR", "DAY", "MON":
		return true
	default:
		return false
	}
}

// IsServiceArticle reports whether an article is usable as a task / time rate.
// Explicit service kind wins; time-based units (h/day/month) also qualify so
// legacy imports stored as product+HUR still work for Zeiterfassung.
func IsServiceArticle(a Article) bool {
	if NormalizeArticleKind(a.Kind) == ArticleKindService {
		return true
	}
	return isTimeBasedUnit(a.Unit)
}
