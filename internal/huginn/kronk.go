package huginn

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// KronkProvider talks to a Kronk model server via OpenAI-compatible HTTP APIs.
type KronkProvider struct {
	baseURL     string
	apiKey      string
	visionModel string
	textModel   string
	httpClient  *http.Client
}

func NewKronkProvider(baseURL, apiKey, visionModel, textModel string, timeout time.Duration) *KronkProvider {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11435"
	}
	if strings.TrimSpace(textModel) == "" {
		textModel = visionModel
	}
	return &KronkProvider{
		baseURL:     baseURL,
		apiKey:      strings.TrimSpace(apiKey),
		visionModel: visionModel,
		textModel:   textModel,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (k *KronkProvider) Name() string        { return "kronk" }
func (k *KronkProvider) TextModel() string   { return k.textModel }
func (k *KronkProvider) VisionModel() string { return k.visionModel }

type kronkChatRequest struct {
	Model          string               `json:"model"`
	Messages       []kronkChatMessage   `json:"messages"`
	Temperature    float64              `json:"temperature"`
	MaxTokens      int                  `json:"max_tokens,omitempty"`
	ResponseFormat *kronkResponseFormat `json:"response_format,omitempty"`
}

type kronkResponseFormat struct {
	Type string `json:"type"`
}

type kronkChatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"` // string or []kronkContentPart
}

type kronkContentPart struct {
	Type     string         `json:"type"`
	Text     string         `json:"text,omitempty"`
	ImageURL *kronkImageURL `json:"image_url,omitempty"`
}

type kronkImageURL struct {
	URL string `json:"url"`
}

type kronkChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (k *KronkProvider) AnalyzeVision(ctx context.Context, req VisionRequest) (string, error) {
	parts := make([]kronkContentPart, 0, 1+len(req.ImagesBase64))
	parts = append(parts, kronkContentPart{Type: "text", Text: req.Prompt})
	for i, img := range req.ImagesBase64 {
		mime := "image/jpeg"
		if i < len(req.MIMETypes) && strings.TrimSpace(req.MIMETypes[i]) != "" {
			mime = req.MIMETypes[i]
		}
		parts = append(parts, kronkContentPart{
			Type: "image_url",
			ImageURL: &kronkImageURL{
				URL: "data:" + mime + ";base64," + img,
			},
		})
	}
	return k.chat(ctx, k.visionModel, kronkChatMessage{Role: "user", Content: parts}, 768, false)
}

func (k *KronkProvider) AnalyzeText(ctx context.Context, req TextRequest) (string, error) {
	prompt := req.Prompt
	if req.Body != "" {
		prompt = prompt + "\n\n--- DOCUMENT TEXT ---\n" + req.Body
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 768
	}
	return k.chat(ctx, k.textModel, kronkChatMessage{Role: "user", Content: prompt}, maxTokens, true)
}

func (k *KronkProvider) chat(ctx context.Context, model string, msg kronkChatMessage, maxTokens int, wantJSON bool) (string, error) {
	payload := kronkChatRequest{
		Model:       model,
		Messages:    []kronkChatMessage{msg},
		Temperature: 0.1,
		MaxTokens:   maxTokens,
	}
	if wantJSON {
		payload.ResponseFormat = &kronkResponseFormat{Type: "json_object"}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, k.baseURL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if k.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+k.apiKey)
	}

	resp, err := k.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("kronk request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("kronk status %d: %s", resp.StatusCode, truncate(string(data), 400))
	}

	var out kronkChatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode kronk response: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("kronk: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("kronk: empty choices")
	}
	return stripCodeFence(strings.TrimSpace(out.Choices[0].Message.Content)), nil
}
