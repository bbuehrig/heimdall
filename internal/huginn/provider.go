package huginn

import (
	"context"
)

// VisionRequest asks a multimodal model to OCR + classify a document.
type VisionRequest struct {
	Prompt       string
	ImagesBase64 []string // raw base64 (no data-URL prefix)
	MIMETypes    []string
}

// TextRequest asks a text model (or vision model without images) to analyze plain text.
type TextRequest struct {
	Prompt string
	Body   string
}

// Provider abstracts local/remote LLM backends.
type Provider interface {
	Name() string
	Model() string
	AnalyzeVision(ctx context.Context, req VisionRequest) (string, error)
	AnalyzeText(ctx context.Context, req TextRequest) (string, error)
}
