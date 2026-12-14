package huginn

import (
	"encoding/json"
	"fmt"
	"strings"

	"heimdall/internal/storage"
)

type analysisJSON struct {
	DocType    string         `json:"doc_type"`
	Title      string         `json:"title"`
	Summary    string         `json:"summary"`
	FullText   string         `json:"full_text"`
	Tags       []string       `json:"tags"`
	Language   string         `json:"language"`
	Confidence float64        `json:"confidence"`
	Extracted  map[string]any `json:"extracted"`
}

func parseAnalysis(raw string) (*storage.AnalysisResult, error) {
	cleaned := stripCodeFence(raw)
	parsed, err := decodeAnalysis(cleaned)
	if err != nil {
		start := strings.Index(cleaned, "{")
		end := strings.LastIndex(cleaned, "}")
		if start >= 0 && end > start {
			parsed, err = decodeAnalysis(cleaned[start : end+1])
		}
	}
	if err != nil || parsed == nil {
		msg := "failed to parse model JSON"
		if err != nil {
			msg += ": " + err.Error()
		}
		return &storage.AnalysisResult{
			FullText:    raw,
			RawResponse: raw,
			Error:       msg,
		}, nil
	}

	extracted := stringifyExtracted(parsed.Extracted)
	normalizeExtracted(extracted)
	docType := normalizeDocType(parsed.DocType)
	conf := parsed.Confidence
	if conf < 0 {
		conf = 0
	}
	if conf > 1 {
		conf = 1
	}
	return &storage.AnalysisResult{
		DocType:     docType,
		Title:       canonicalizeTitle(docType, parsed.Language, parsed.Title, extracted),
		Summary:     strings.TrimSpace(parsed.Summary),
		FullText:    parsed.FullText,
		Tags:        normalizeTags(parsed.Tags),
		Language:    normalizeLanguage(parsed.Language),
		Confidence:  conf,
		Extracted:   extracted,
		RawResponse: raw,
	}, nil
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return tags
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func normalizeLanguage(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if i := strings.IndexAny(lang, "-_"); i > 0 {
		lang = lang[:i]
	}
	switch lang {
	case "de", "en", "es", "pt", "fr", "it", "nl", "da", "sv", "pl", "ru", "uk",
		"cs", "hu", "ro", "tr", "el", "ar", "zh", "ja", "ko", "hi", "ne":
		return lang
	case "ger", "deu":
		return "de"
	case "eng":
		return "en"
	case "gre", "ell":
		return "el"
	case "ukr":
		return "uk"
	case "swe":
		return "sv"
	case "tur":
		return "tr"
	case "rum", "ron":
		return "ro"
	default:
		if lang == "" {
			return "en"
		}
		return lang
	}
}

func normalizeDocType(t string) string {
	s := strings.ToLower(strings.TrimSpace(t))
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	switch s {
	case "rechnung", "rechnungen", "kaufrechnung", "invoice", "invoices",
		"faktura", "factura", "facture", "fattura", "factuur", "fatura",
		"τιμολόγιο", "рахунок", "фактура", "فاتورة":
		return "invoice"
	case "beleg", "quittung", "kassenbeleg", "kassenbon", "receipt", "receipts",
		"recibo", "reçu", "ricevuta", "kvittering", "kvitto", "paragon",
		"chitanță", "chitanta", "απόδειξη", "إيصال":
		return "receipt"
	case "vertrag", "contract", "contracts", "contrat", "contratto",
		"σύμβαση", "sözleşme", "договір", "عقد":
		return "contract"
	case "brief", "anschreiben", "letter", "letters", "lettre", "lettera",
		"επιστολή", "mektup", "лист", "رسالة":
		return "letter"
	case "email", "mail", "e mail", "e-mail", "correo", "courriel":
		return "email"
	case "ausweis", "id", "identity", "personalausweis", "passport",
		"reisepass", "id document", "kimlik", "ταυτότητα", "هوية":
		return "id"
	case "bank", "bank statement", "bankstatement", "bank_statement", "account statement",
		"kontoauszug", "kontoauszüge", "saldenmitteilung", "statement of account":
		return "bank"
	case "recruiting", "recruitment", "bewerbung", "bewerbungsunterlagen",
		"lebenslauf", "curriculum vitae", "cv", "kandidatendeckblatt", "deckblatt":
		return "recruiting"
	case "tax", "taxes", "steuer", "steuern", "steuerbescheid", "steuererklaerung",
		"steuererklärung", "finanzamt", "umsatzsteuer", "einkommensteuer", "gewerbesteuer":
		return "tax"
	case "other", "sonstiges", "unbekannt", "unknown", "misc", "autre", "":
		return "other"
	default:
		// Fuzzy: contain common stems.
		switch {
		case strings.Contains(s, "invoice"), strings.Contains(s, "rechnung"),
			strings.Contains(s, "faktura"), strings.Contains(s, "factura"):
			return "invoice"
		case strings.Contains(s, "receipt"), strings.Contains(s, "quittung"),
			strings.Contains(s, "beleg"):
			return "receipt"
		case strings.Contains(s, "contract"), strings.Contains(s, "vertrag"):
			return "contract"
		case strings.Contains(s, "bank statement"), strings.Contains(s, "kontoauszug"),
			strings.Contains(s, "account statement"):
			return "bank"
		case strings.Contains(s, "recruit"), strings.Contains(s, "lebenslauf"),
			strings.Contains(s, "bewerbung"), strings.Contains(s, "kandidat"):
			return "recruiting"
		case strings.Contains(s, "steuer"), strings.Contains(s, "finanzamt"),
			strings.Contains(s, "tax"):
			return "tax"
		default:
			return "other"
		}
	}
}

func decodeAnalysis(s string) (*analysisJSON, error) {
	var parsed analysisJSON
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func stringifyExtracted(in map[string]any) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if v == nil {
			out[k] = ""
			continue
		}
		switch t := v.(type) {
		case string:
			out[k] = t
		case float64:
			out[k] = trimFloat(t)
		case bool:
			out[k] = fmt.Sprintf("%t", t)
		default:
			b, err := json.Marshal(t)
			if err != nil {
				out[k] = fmt.Sprint(t)
				continue
			}
			out[k] = string(b)
		}
	}
	return out
}

func trimFloat(f float64) string {
	s := fmt.Sprintf("%v", f)
	return s
}

func extractCorrectedText(raw string) string {
	cleaned := stripCodeFence(raw)
	var probe struct {
		CorrectedText string `json:"corrected_text"`
		FullText      string `json:"full_text"`
	}
	try := func(s string) string {
		if err := json.Unmarshal([]byte(s), &probe); err != nil {
			return ""
		}
		if strings.TrimSpace(probe.CorrectedText) != "" {
			return strings.TrimSpace(probe.CorrectedText)
		}
		return strings.TrimSpace(probe.FullText)
	}
	if out := try(cleaned); out != "" {
		return out
	}
	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start >= 0 && end > start {
		return try(cleaned[start : end+1])
	}
	// If the model returned plain text, accept it when substantial.
	if !strings.HasPrefix(cleaned, "{") && len(cleaned) > 40 {
		return cleaned
	}
	return ""
}

// extractFullTextLoose pulls a full_text field from messy model output.
func extractFullTextLoose(raw string) string {
	cleaned := stripCodeFence(raw)
	var probe struct {
		FullText string `json:"full_text"`
	}
	if err := json.Unmarshal([]byte(cleaned), &probe); err == nil && probe.FullText != "" {
		return probe.FullText
	}
	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start >= 0 && end > start {
		if err := json.Unmarshal([]byte(cleaned[start:end+1]), &probe); err == nil && probe.FullText != "" {
			return probe.FullText
		}
	}
	return ""
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
