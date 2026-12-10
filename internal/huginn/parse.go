package huginn

import (
	"encoding/json"
	"strings"

	"heimdall/internal/storage"
)

type analysisJSON struct {
	DocType    string            `json:"doc_type"`
	Title      string            `json:"title"`
	Summary    string            `json:"summary"`
	FullText   string            `json:"full_text"`
	Tags       []string          `json:"tags"`
	Language   string            `json:"language"`
	Confidence float64           `json:"confidence"`
	Extracted  map[string]string `json:"extracted"`
}

func parseAnalysis(raw string) (*storage.AnalysisResult, error) {
	cleaned := stripCodeFence(raw)
	var parsed analysisJSON
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		// try to extract first JSON object
		start := strings.Index(cleaned, "{")
		end := strings.LastIndex(cleaned, "}")
		if start >= 0 && end > start {
			if err2 := json.Unmarshal([]byte(cleaned[start:end+1]), &parsed); err2 != nil {
				return &storage.AnalysisResult{
					FullText:    raw,
					RawResponse: raw,
					Error:       "failed to parse model JSON: " + err.Error(),
				}, nil
			}
		} else {
			return &storage.AnalysisResult{
				FullText:    raw,
				RawResponse: raw,
				Error:       "failed to parse model JSON: " + err.Error(),
			}, nil
		}
	}

	return &storage.AnalysisResult{
		DocType:     parsed.DocType,
		Title:       parsed.Title,
		Summary:     parsed.Summary,
		FullText:    parsed.FullText,
		Tags:        parsed.Tags,
		Language:    parsed.Language,
		Confidence:  parsed.Confidence,
		Extracted:   parsed.Extracted,
		RawResponse: raw,
	}, nil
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
