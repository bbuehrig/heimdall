package huginn

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"heimdall/internal/storage"
)

var (
	reKontoauszugPeriod = regexp.MustCompile(`(?i)Kontoauszug\s+(\d{1,2})\s*/\s*((?:19|20)\d{2})`)
	reThema             = regexp.MustCompile(`(?i)(?:Thema|Betreff|Subject)\s*:\s*(.+?)(?:\n|$|Sehr geehrte|Dear )`)
	reQuittungNr        = regexp.MustCompile(`(?i)QUITTUNG\s*Nr\.?\s*:?\s*([A-Z0-9][-A-Z0-9/. ]{4,40})`)
	reFilenameAuszugYM  = regexp.MustCompile(`(?i)Auszug_((?:19|20)\d{2})_(\d{2})`)
)

// refinePresentation fixes titles/tags/fields for well-known DE business document kinds.
func refinePresentation(res *storage.AnalysisResult, text, path string) {
	if res == nil {
		return
	}
	if res.Extracted == nil {
		res.Extracted = map[string]string{}
	}
	lowPath := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	base := filepath.Base(lowPath)
	kind := documentKindFromPath(lowPath, base)

	switch kind {
	case "newsletter":
		res.DocType = "other"
		if t := titleFromFilename(path); t != "" {
			res.Title = t
		}
		res.Tags = mergeTags(dropTags(res.Tags, "tax", "steuer", "finanzamt", "invoice", "rechnung"), "rundschreiben", "tipps")
	case "kontoauszug":
		scrubInvoiceLikeFields(res)
		res.DocType = "bank"
		res.Title = kontoauszugTitle(text, path, res.Extracted)
		res.Tags = mergeTags(dropTags(res.Tags, "rechnung", "invoice", "beleg", "receipt"), "kontoauszug", "bank")
	case "kandidatendeckblatt", "recruiting":
		res.DocType = "recruiting"
		res.Title = kandidatenTitle(text, path, res.Extracted)
		res.Tags = mergeTags(dropTags(res.Tags, "rechnung", "invoice", "contract"), "recruiting", "bewerbung", "cv")
	case "gewerbeanmeldung", "gewerbeabmeldung", "gewerbeummeldung", "gewerbe":
		res.DocType = "other"
		res.Title = gewerbeTitle(kind, path, text)
		res.Tags = mergeTags(dropTags(res.Tags, "contract", "vertrag", "invoice"), "gewerbe")
	case "quittung_gewerbe":
		res.DocType = "receipt"
		if v := firstMatch(reQuittungNr, text, 1); v != "" {
			res.Extracted["invoice_number"] = strings.ReplaceAll(strings.TrimSpace(v), " ", "")
		}
		if strings.TrimSpace(res.Extracted["vendor"]) == "" {
			if strings.Contains(strings.ToLower(text), "hannover") {
				res.Extracted["vendor"] = "Landeshauptstadt Hannover"
			}
		}
		res.Title = quittungGewerbeTitle(res.Extracted)
		res.Tags = mergeTags(res.Tags, "gewerbe", "gebühr", "quittung")
	}

	// Tax letters / Finanzamt: prefer Thema/Betreff; promote to tax unless already invoice/receipt.
	// Never promote newsletters / tip sheets just because the letterhead mentions Steuer.
	if kind != "newsletter" && (res.DocType == "letter" || res.DocType == "tax" || kind == "letter_tax" || kind == "tax") {
		if (kind == "letter_tax" || kind == "tax") &&
			res.DocType != "invoice" && res.DocType != "receipt" {
			res.DocType = "tax"
			res.Tags = mergeTags(res.Tags, "steuer", "finanzamt")
		}
		if subj := letterSubject(text); subj != "" && (res.DocType == "tax" || res.DocType == "letter") {
			res.Title = cleanTitle(subj)
		}
	}

	// Drop stale bank titles/tags when the type was demoted away from bank.
	if res.DocType != "bank" {
		if looksLikeBankTitle(res.Title) {
			if t := titleFromFilename(path); t != "" {
				res.Title = t
			}
		}
		res.Tags = dropTags(res.Tags, "bank", "kontoauszug")
	}

	// Drop stale invoice / tax-notice titles when the type no longer matches.
	if res.DocType != "invoice" && res.DocType != "receipt" && looksLikeInvoiceTitle(res.Title) {
		if t := titleFromFilename(path); t != "" {
			res.Title = t
		}
		res.Tags = dropTags(res.Tags, "invoice", "rechnung")
	}
	if res.DocType != "tax" && looksLikeTaxNoticeTitle(res.Title) {
		if t := titleFromFilename(path); t != "" {
			res.Title = t
		}
	}

	// Generic model titles ("Invoice", "Contract", …) → filename fallback when still empty-ish.
	if isGenericTitle(res.Title) || looksLikeWrongInvoiceTitle(res.Title, kind) {
		if kind == "kontoauszug" {
			res.Title = kontoauszugTitle(text, path, res.Extracted)
		} else if t := titleFromFilename(path); t != "" {
			res.Title = t
		}
	}
}

func looksLikeBankTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	return strings.HasPrefix(t, "kontoauszug") || strings.HasPrefix(t, "bank statement") ||
		strings.HasPrefix(t, "saldenmitteilung")
}

func looksLikeInvoiceTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	return strings.HasPrefix(t, "rechnung") || strings.HasPrefix(t, "invoice") ||
		strings.HasPrefix(t, "faktura")
}

func looksLikeTaxNoticeTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	return strings.Contains(t, "einkommensteuerbescheid") || strings.Contains(t, "steuerbescheid") ||
		strings.Contains(t, "gewerbesteuerbescheid") || strings.Contains(t, "umsatzsteuerbescheid")
}

func documentKindFromPath(lowPath, base string) string {
	switch {
	case strings.Contains(lowPath, "/tipps/") || strings.Contains(base, "wissenswertes") ||
		strings.Contains(base, "rundschreiben"):
		return "newsletter"
	case strings.Contains(lowPath, "kontoauszug") || strings.Contains(base, "auszug_"):
		return "kontoauszug"
	case strings.Contains(base, "kandidatendeckblatt") ||
		(strings.Contains(base, "deckblatt") && strings.Contains(lowPath, "/cv/")):
		return "kandidatendeckblatt"
	// Match recruiting folders / AXTERA packs — not the substring "recruit" alone
	// (avoids false hits); require path segment or clear CV markers.
	case strings.Contains(base, "axtera") || strings.Contains(lowPath, "/recruit") ||
		strings.Contains(lowPath, "/cv/") || strings.Contains(base, "lebenslauf") ||
		strings.Contains(base, "bewerbung"):
		return "recruiting"
	case strings.Contains(base, "quittung") && strings.Contains(base, "gewerbe"):
		return "quittung_gewerbe"
	case strings.Contains(base, "gewerbeabmeldung") || strings.Contains(lowPath, "gewerbeabmeldung"):
		return "gewerbeabmeldung"
	case strings.Contains(base, "gewerbeummeldung") || strings.Contains(lowPath, "gewerbeummeldung"):
		return "gewerbeummeldung"
	case strings.Contains(base, "gewerbeanmeldung") || strings.Contains(base, "gewerbe-ab-anmeldung") ||
		strings.Contains(base, "gewerbe-anmeldung") || strings.Contains(lowPath, "gewerbeanmeldung"):
		return "gewerbeanmeldung"
	case strings.Contains(base, "gewerbe-ab-anmeldung"):
		return "gewerbeanmeldung"
	case strings.Contains(lowPath, "/gewerbe/") && (strings.Contains(base, "anmeldung") || strings.Contains(base, "abmeldung") || strings.Contains(base, "ummeldung")):
		if strings.Contains(base, "abmeldung") {
			return "gewerbeabmeldung"
		}
		if strings.Contains(base, "ummeldung") {
			return "gewerbeummeldung"
		}
		return "gewerbeanmeldung"
	case strings.Contains(lowPath, "steuernummer") || strings.Contains(base, "steuernummern"):
		return "letter_tax"
	case strings.Contains(lowPath, "/finanzamt/") || strings.Contains(lowPath, "/gewerbesteuer/") ||
		strings.Contains(base, "steuererkl") || strings.Contains(base, "einkommensteuer") ||
		strings.Contains(base, "umsatzsteuer") || strings.Contains(base, "gewerbesteuer") ||
		strings.Contains(base, "bescheid") || strings.Contains(base, "voranmeldung"):
		return "tax"
	default:
		return ""
	}
}

func scrubInvoiceLikeFields(res *storage.AnalysisResult) {
	// Bank statement reference numbers are not invoice numbers.
	nr := strings.TrimSpace(res.Extracted["invoice_number"])
	if nr != "" && (strings.Contains(nr, "-NI") || strings.Count(nr, "-") >= 2) {
		res.Extracted["invoice_number"] = ""
	}
	// Closing balance is not an invoice amount — keep IBAN/date/vendor useful.
}

func kontoauszugTitle(text, path string, extracted map[string]string) string {
	period := ""
	if m := reKontoauszugPeriod.FindStringSubmatch(text); len(m) == 3 {
		period = stripLeadingZero(m[1]) + "/" + m[2]
	}
	if period == "" {
		if m := reFilenameAuszugYM.FindStringSubmatch(filepath.Base(path)); len(m) == 3 {
			period = stripLeadingZero(m[2]) + "/" + m[1]
		}
	}
	bank := strings.TrimSpace(extracted["vendor"])
	if bank == "" {
		low := strings.ToLower(path)
		switch {
		case strings.Contains(low, "stadtsparkasse"):
			bank = "Stadtsparkasse Burgdorf"
		case strings.Contains(low, "sparkasse"):
			bank = "Sparkasse"
		}
	}
	switch {
	case period != "" && bank != "":
		return fmt.Sprintf("Kontoauszug %s – %s", period, bank)
	case period != "":
		return "Kontoauszug " + period
	case bank != "":
		return "Kontoauszug – " + bank
	default:
		return "Kontoauszug"
	}
}

func kandidatenTitle(text, path string, extracted map[string]string) string {
	name := strings.TrimSpace(extracted["customer"])
	if name == "" {
		// Prefer person name from common CV patterns in text.
		if strings.Contains(text, "Bastian Bührig") || strings.Contains(text, "Bastian Buhrig") {
			name = "Bastian Bührig"
		}
	}
	if name == "" {
		name = titleFromFilename(path)
		name = strings.ReplaceAll(name, "AXTERA ", "")
		name = strings.ReplaceAll(name, "Axtera ", "")
	}
	if name != "" && !strings.EqualFold(name, "Kandidatendeckblatt") {
		return "Kandidatendeckblatt – " + name
	}
	return "Kandidatendeckblatt"
}

func gewerbeTitle(kind, path, text string) string {
	label := "Gewerbeangelegenheit"
	switch kind {
	case "gewerbeanmeldung":
		label = "Gewerbeanmeldung"
	case "gewerbeabmeldung":
		label = "Gewerbeabmeldung"
	case "gewerbeummeldung":
		label = "Gewerbeummeldung"
	}
	// Filename often has business name: "mediatankstelle Gewerbe-Ab-Anmeldung"
	base := titleFromFilename(path)
	baseLow := strings.ToLower(base)
	for _, noise := range []string{
		"gewerbe ab anmeldung", "gewerbe-ab-anmeldung", "gewerbeanmeldung",
		"gewerbeabmeldung", "gewerbeummeldung", "gewerbe anmeldung", "gewerbe abmeldung",
	} {
		baseLow = strings.ReplaceAll(baseLow, noise, "")
	}
	extra := strings.Join(strings.Fields(baseLow), " ")
	// Restore simple proper casing from original tokens if useful.
	if extra != "" && len(extra) < 60 && !strings.Contains(strings.ToLower(label), extra) {
		// Use original filename words excluding dates.
		parts := strings.Fields(base)
		var keep []string
		for _, p := range parts {
			pl := strings.ToLower(p)
			if regexp.MustCompile(`^\d+$`).MatchString(p) {
				continue
			}
			if strings.Contains(pl, "gewerbe") || pl == "ab" || pl == "anmeldung" || pl == "abmeldung" || pl == "ummeldung" {
				continue
			}
			keep = append(keep, p)
		}
		if len(keep) > 0 {
			return label + " – " + strings.Join(keep, " ")
		}
	}
	_ = text
	return label
}

func quittungGewerbeTitle(extracted map[string]string) string {
	vendor := strings.TrimSpace(extracted["vendor"])
	amount := strings.TrimSpace(extracted["amount"])
	nr := strings.TrimSpace(extracted["invoice_number"])
	title := "Quittung Gewerbeabmeldung"
	if nr != "" {
		title = fmt.Sprintf("Quittung %s", nr)
	}
	switch {
	case vendor != "" && amount != "":
		return fmt.Sprintf("%s – %s (%s €)", title, vendor, amount)
	case vendor != "":
		return title + " – " + vendor
	case amount != "":
		return fmt.Sprintf("%s (%s €)", title, amount)
	default:
		return title
	}
}

func letterSubject(text string) string {
	if m := reThema.FindStringSubmatch(text); len(m) > 1 {
		s := cleanTitle(m[1])
		// ODTs sometimes concatenate without newline: "…nummerSehr geehrte"
		if i := strings.Index(s, "Sehr geehrte"); i > 0 {
			s = strings.TrimSpace(s[:i])
		}
		if len(s) >= 8 && len(s) <= 160 {
			return s
		}
	}
	// Fallback: "Thema: …" without newline (odt flattened).
	if i := strings.Index(strings.ToLower(text), "thema:"); i >= 0 {
		rest := strings.TrimSpace(text[i+6:])
		for _, stop := range []string{"Sehr geehrte", "Dear ", "hiermit"} {
			if j := strings.Index(rest, stop); j > 0 {
				rest = rest[:j]
				break
			}
		}
		s := cleanTitle(rest)
		if len(s) >= 8 && len(s) <= 160 {
			return s
		}
	}
	return ""
}

func looksLikeWrongInvoiceTitle(title, kind string) bool {
	if kind != "kontoauszug" {
		return false
	}
	t := strings.ToLower(title)
	return strings.Contains(t, "rechnung") || strings.Contains(t, "invoice")
}

func stripLeadingZero(s string) string {
	if len(s) == 2 && s[0] == '0' {
		return s[1:]
	}
	return s
}

func dropTags(existing []string, drop ...string) []string {
	bad := map[string]bool{}
	for _, d := range drop {
		bad[strings.ToLower(d)] = true
	}
	out := make([]string, 0, len(existing))
	for _, t := range existing {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" || bad[t] {
			continue
		}
		out = append(out, t)
	}
	return out
}

func mergeTags(existing []string, add ...string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(existing)+len(add))
	for _, t := range existing {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	for _, t := range add {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}
