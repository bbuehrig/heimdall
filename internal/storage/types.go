package storage

import "time"

// Document is the logical DMS document (may have many file versions).
type Document struct {
	ID           string            `json:"id"`
	RelativePath string            `json:"relative_path"`
	FileName     string            `json:"file_name"`
	ContentType  string            `json:"content_type,omitempty"`
	CurrentHash  string            `json:"current_hash"`
	VersionCount int               `json:"version_count"`
	SizeBytes    int64             `json:"size_bytes"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Tags         []string          `json:"tags,omitempty"`
	DocType      string            `json:"doc_type,omitempty"`
	Title        string            `json:"title,omitempty"`
	Summary      string            `json:"summary,omitempty"`
	Extracted    map[string]string `json:"extracted,omitempty"`
	// PlainText is extract-once body text (office/pdf-text/txt/OCR) for search
	// and classification reuse — filled on ingest or after OCR, before LLM.
	PlainText       string `json:"plain_text,omitempty"`
	PlainTextSource string `json:"plain_text_source,omitempty"`
	Analysis        *AnalysisResult `json:"analysis,omitempty"`
	NeedsAnalyze    bool            `json:"needs_analyze"`
	// Archived marks a document as shelved (hidden from Activity by default).
	Archived bool `json:"archived,omitempty"`
	// ArchivedAt is set when the document enters the archive.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	// PreArchivePath is the relative working path before a physical archive move.
	PreArchivePath string `json:"pre_archive_path,omitempty"`
}

// Version describes an immutable snapshot under .heimdall/versions.
type Version struct {
	Number    int       `json:"number"`
	Hash      string    `json:"hash"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
	FileName  string    `json:"file_name"`
}

// AnalysisResult is produced by HUGINN (vision/OCR + classification).
type AnalysisResult struct {
	Provider    string            `json:"provider"`
	Model       string            `json:"model"`
	AnalyzedAt  time.Time         `json:"analyzed_at"`
	DocType     string            `json:"doc_type,omitempty"`
	Title       string            `json:"title,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	FullText    string            `json:"full_text,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Extracted   map[string]string `json:"extracted,omitempty"`
	Language    string            `json:"language,omitempty"`
	Confidence  float64           `json:"confidence,omitempty"`
	RawResponse string            `json:"raw_response,omitempty"`
	Error       string            `json:"error,omitempty"`
}
