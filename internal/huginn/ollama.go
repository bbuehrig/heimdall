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

type OllamaProvider struct {
	baseURL     string
	visionModel string
	textModel   string
	httpClient  *http.Client
}

func NewOllamaProvider(baseURL, visionModel, textModel string, timeout time.Duration) *OllamaProvider {
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.TrimSpace(textModel) == "" {
		textModel = visionModel
	}
	return &OllamaProvider{
		baseURL:     baseURL,
		visionModel: visionModel,
		textModel:   textModel,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (o *OllamaProvider) Name() string        { return "ollama" }
func (o *OllamaProvider) TextModel() string   { return o.textModel }
func (o *OllamaProvider) VisionModel() string { return o.visionModel }

type ollamaGenerateRequest struct {
	Model   string         `json:"model"`
	Prompt  string         `json:"prompt"`
	Images  []string       `json:"images,omitempty"`
	Format  string         `json:"format,omitempty"` // "json" steers structured output
	Stream  bool           `json:"stream"`
	Options map[string]any `json:"options,omitempty"`
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

func (o *OllamaProvider) AnalyzeVision(ctx context.Context, req VisionRequest) (string, error) {
	body := ollamaGenerateRequest{
		Model:  o.visionModel,
		Prompt: req.Prompt,
		Images: req.ImagesBase64,
		Format: "json",
		Stream: false,
		Options: map[string]any{
			"temperature": 0.1,
		},
	}
	return o.generate(ctx, body)
}

func (o *OllamaProvider) AnalyzeText(ctx context.Context, req TextRequest) (string, error) {
	prompt := req.Prompt
	if req.Body != "" {
		prompt = prompt + "\n\n--- DOCUMENT TEXT ---\n" + req.Body
	}
	body := ollamaGenerateRequest{
		Model:  o.textModel,
		Prompt: prompt,
		Format: "json",
		Stream: false,
		Options: map[string]any{
			"temperature": 0.1,
			"num_predict": textPredict(req.MaxTokens),
		},
	}
	return o.generate(ctx, body)
}

func (o *OllamaProvider) generate(ctx context.Context, payload ollamaGenerateRequest) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/generate", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama status %d: %s", resp.StatusCode, truncate(string(data), 400))
	}

	var out ollamaGenerateResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode ollama response: %w", err)
	}
	if out.Error != "" {
		return "", fmt.Errorf("ollama: %s", out.Error)
	}
	return strings.TrimSpace(out.Response), nil
}

func textPredict(maxTokens int) int {
	if maxTokens <= 0 {
		return 768
	}
	return maxTokens
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
