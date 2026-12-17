package storage

// SearchHit is a ranked document or SKALD entity match for a query.
type SearchHit struct {
	Document
	Score   int      `json:"score"`
	Matches []string `json:"matches,omitempty"`
	// Source is empty/"document" for files, or "skald" for invoicing entities.
	Source string `json:"source,omitempty"`
	// Entity is the SKALD kind when Source is "skald": invoice, customer, project, article, task, time.
	Entity string `json:"entity,omitempty"`
	// EntityID is the real SKALD id when Document.ID is a synthetic search row id.
	EntityID string `json:"entity_id,omitempty"`
}

// SearchResult is the payload for document search (produced by MUNINN).
type SearchResult struct {
	Query      string      `json:"query"`
	PathPrefix string      `json:"path_prefix,omitempty"`
	Total      int         `json:"total"`
	Hits       []SearchHit `json:"hits"`
	// Partial is true while a streamed search is still scanning (more lines follow).
	Partial bool   `json:"partial,omitempty"`
	Phase   string `json:"phase,omitempty"` // meta | body | fts | done
}
