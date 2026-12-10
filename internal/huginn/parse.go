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
	docType := normalizeDocType(parsed.DocType)
	return &storage.AnalysisResult{
		DocType:     docType,
		Title:       canonicalizeTitle(docType, parsed.Language, parsed.Title, extracted),
		Summary:     parsed.Summary,
		FullText:    parsed.FullText,
		Tags:        parsed.Tags,
		Language:    parsed.Language,
		Confidence:  parsed.Confidence,
		Extracted:   extracted,
		RawResponse: raw,
	}, nil
}

func normalizeDocType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "rechnung", "rechnungen", "kaufrechnung", "invoice", "invoices", "faktura", "factura":
		return "invoice"
	case "beleg", "quittung", "kassenbeleg", "receipt", "receipts":
		return "receipt"
	case "vertrag", "contract", "contracts":
		return "contract"
	case "brief", "anschreiben", "letter", "letters":
		return "letter"
	case "email", "mail", "e-mail", "e_mail":
		return "email"
	case "ausweis", "id", "identity", "personalausweis":
		return "id"
	case "other", "sonstiges", "unbekannt", "unknown", "":
		return "other"
	default:
		return "other"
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
