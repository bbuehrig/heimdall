package huginn

import (
	"context"
)

// VisionRequest asks a multimodal model to OCR a document page/image.
type VisionRequest struct {
	Prompt       string
	ImagesBase64 []string // raw base64 (no data-URL prefix)
	MIMETypes    []string
}

// TextRequest asks a text model to classify or correct plain document text.
type TextRequest struct {
	Prompt    string
	Body      string
	MaxTokens int // 0 keeps the provider default
}

// Provider abstracts local/remote LLM backends.
type Provider interface {
	Name() string
	TextModel() string
	VisionModel() string
	AnalyzeVision(ctx context.Context, req VisionRequest) (string, error)
	AnalyzeText(ctx context.Context, req TextRequest) (string, error)
}
