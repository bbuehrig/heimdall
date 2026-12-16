package huginn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestKronkProviderAnalyzeText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("auth %q", got)
		}
		var body kronkChatRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "text-model" {
			t.Fatalf("model %q", body.Model)
		}
		if body.ResponseFormat == nil || body.ResponseFormat.Type != "json_object" {
			t.Fatalf("response_format %#v", body.ResponseFormat)
		}
		_ = json.NewEncoder(w).Encode(kronkChatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: "```json\n{\"doc_type\":\"invoice\"}\n```"}}},
		})
	}))
	defer srv.Close()

	p := NewKronkProvider(srv.URL, "test-key", "vision-model", "text-model", time.Second)
	out, err := p.AnalyzeText(context.Background(), TextRequest{Prompt: "classify", Body: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if out != `{"doc_type":"invoice"}` {
		t.Fatalf("got %q", out)
	}
	if p.Name() != "kronk" || p.VisionModel() != "vision-model" || p.TextModel() != "text-model" {
		t.Fatalf("meta %#v %#v %#v", p.Name(), p.VisionModel(), p.TextModel())
	}
}

func TestKronkProviderAnalyzeVision(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body kronkChatRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(body.Messages[0].Content)
		var parts []kronkContentPart
		if err := json.Unmarshal(raw, &parts); err != nil {
			t.Fatalf("content parts: %v (%s)", err, raw)
		}
		if len(parts) != 2 || parts[0].Type != "text" || parts[1].Type != "image_url" {
			t.Fatalf("parts %#v", parts)
		}
		if !strings.HasPrefix(parts[1].ImageURL.URL, "data:image/png;base64,") {
			t.Fatalf("image url %q", parts[1].ImageURL.URL)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": `{"ok":true}`}},
			},
		})
	}))
	defer srv.Close()

	p := NewKronkProvider(srv.URL, "", "vl", "tx", time.Second)
	out, err := p.AnalyzeVision(context.Background(), VisionRequest{
		Prompt:       "ocr",
		ImagesBase64: []string{"abc"},
		MIMETypes:    []string{"image/png"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out != `{"ok":true}` {
		t.Fatalf("got %q", out)
	}
}
