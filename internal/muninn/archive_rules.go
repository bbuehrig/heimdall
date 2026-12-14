package muninn

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"heimdall/internal/core"
	"heimdall/internal/storage"
)

// ArchiveRuleHit is one document matched by a rule (preview or apply).
type ArchiveRuleHit struct {
	DocumentID   string    `json:"document_id"`
	RelativePath string    `json:"relative_path"`
	Title        string    `json:"title,omitempty"`
	DocType      string    `json:"doc_type,omitempty"`
	AgeDate      time.Time `json:"age_date"`
	RuleIndex    int       `json:"rule_index"`
	RuleAge      string    `json:"rule_older_than"`
}

// ArchiveRulesResult is the payload for preview/apply.
type ArchiveRulesResult struct {
	DryRun    bool             `json:"dry_run"`
	Matched   int              `json:"matched"`
	Archived  int              `json:"archived,omitempty"`
	Skipped   int              `json:"skipped,omitempty"`
	Errors    []string         `json:"errors,omitempty"`
	Hits      []ArchiveRuleHit `json:"hits"`
	Rules     int              `json:"rules"`
	Evaluated int              `json:"evaluated"`
}

// ParseAgeDuration parses Go durations plus day/year suffixes (365d, 10y).
func ParseAgeDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, fmt.Errorf("empty older_than")
	}
	if n, ok := trimIntSuffix(s, "y"); ok {
		if n <= 0 {
			return 0, fmt.Errorf("invalid older_than %q", s)
		}
		return time.Duration(n) * 365 * 24 * time.Hour, nil
	}
	if n, ok := trimIntSuffix(s, "w"); ok {
		if n <= 0 {
			return 0, fmt.Errorf("invalid older_than %q", s)
		}
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	}
	if n, ok := trimIntSuffix(s, "d"); ok {
		if n <= 0 {
			return 0, fmt.Errorf("invalid older_than %q", s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("older_than %q: %w", s, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("older_than must be positive")
	}
	return d, nil
}

func trimIntSuffix(s, suf string) (int, bool) {
	if !strings.HasSuffix(s, suf) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(s, suf)))
	if err != nil {
		return 0, false
	}
	return n, true
}

// DocumentAgeDate picks the best date for age-based archive rules:
// extracted document date, else CreatedAt, else UpdatedAt.
func DocumentAgeDate(doc *storage.Document) time.Time {
	if doc == nil {
		return time.Time{}
	}
	if d := parseExtractedDate(doc); !d.IsZero() {
		return d
	}
	if !doc.CreatedAt.IsZero() {
		return doc.CreatedAt
	}
	return doc.UpdatedAt
}

func parseExtractedDate(doc *storage.Document) time.Time {
	candidates := []string{}
	if doc.Extracted != nil {
		candidates = append(candidates, doc.Extracted["date"], doc.Extracted["Date"])
	}
	if doc.Analysis != nil && doc.Analysis.Extracted != nil {
		candidates = append(candidates, doc.Analysis.Extracted["date"], doc.Analysis.Extracted["Date"])
	}
	for _, raw := range candidates {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		for _, layout := range []string{
			time.RFC3339, "2006-01-02", "02.01.2006", "2006/01/02", "02/01/2006",
		} {
			if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
				return t.UTC()
			}
		}
	}
	return time.Time{}
}

func ruleMatchesType(rule core.ArchiveRule, docType string) bool {
	if len(rule.DocTypes) == 0 {
		return true
	}
	dt := strings.ToLower(strings.TrimSpace(docType))
	for _, want := range rule.DocTypes {
		if strings.ToLower(strings.TrimSpace(want)) == dt {
			return true
		}
	}
	return false
}

// MatchArchiveRules returns active documents that match any configured rule.
func MatchArchiveRules(docs []storage.Document, rules []core.ArchiveRule, now time.Time) ([]ArchiveRuleHit, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	parsed := make([]time.Duration, len(rules))
	for i, r := range rules {
		d, err := ParseAgeDuration(r.OlderThan)
		if err != nil {
			return nil, fmt.Errorf("archive_rules[%d]: %w", i, err)
		}
		parsed[i] = d
	}

	hits := make([]ArchiveRuleHit, 0)
	seen := map[string]struct{}{}
	for _, doc := range docs {
		if doc.Archived {
			continue
		}
		age := DocumentAgeDate(&doc)
		if age.IsZero() {
			continue
		}
		for i, rule := range rules {
			if !ruleMatchesType(rule, doc.DocType) {
				continue
			}
			if now.Sub(age) < parsed[i] {
				continue
			}
			if _, ok := seen[doc.ID]; ok {
				break
			}
			seen[doc.ID] = struct{}{}
			title := doc.Title
			if title == "" {
				title = doc.FileName
			}
			hits = append(hits, ArchiveRuleHit{
				DocumentID:   doc.ID,
				RelativePath: doc.RelativePath,
				Title:        title,
				DocType:      doc.DocType,
				AgeDate:      age,
				RuleIndex:    i,
				RuleAge:      rule.OlderThan,
			})
			break
		}
	}
	return hits, nil
}

// PreviewArchiveRules lists matches without archiving.
func (s *Service) PreviewArchiveRules(rules []core.ArchiveRule) (ArchiveRulesResult, error) {
	return s.runArchiveRules(rules, true)
}

// ApplyArchiveRules archives all matching active documents.
func (s *Service) ApplyArchiveRules(rules []core.ArchiveRule) (ArchiveRulesResult, error) {
	return s.runArchiveRules(rules, false)
}

func (s *Service) runArchiveRules(rules []core.ArchiveRule, dryRun bool) (ArchiveRulesResult, error) {
	out := ArchiveRulesResult{DryRun: dryRun, Rules: len(rules), Hits: []ArchiveRuleHit{}}
	if len(rules) == 0 {
		return out, nil
	}
	docs, err := s.store.ListActive()
	if err != nil {
		return out, err
	}
	out.Evaluated = len(docs)
	hits, err := MatchArchiveRules(docs, rules, time.Now().UTC())
	if err != nil {
		return out, err
	}
	out.Hits = hits
	out.Matched = len(hits)
	if dryRun {
		return out, nil
	}
	for _, h := range hits {
		doc, err := s.store.Archive(h.DocumentID)
		if err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("%s: %v", h.DocumentID, err))
			out.Skipped++
			continue
		}
		if err := s.Upsert(doc); err != nil {
			s.log.Warn("archive rule upsert failed", "id", h.DocumentID, "err", err)
		}
		out.Archived++
	}
	return out, nil
}
