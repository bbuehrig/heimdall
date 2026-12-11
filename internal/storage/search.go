package storage

// SearchHit is a ranked document match for a query.
type SearchHit struct {
	Document
	Score   int      `json:"score"`
	Matches []string `json:"matches,omitempty"`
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
