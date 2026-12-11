package huginn

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"heimdall/internal/core"
	"heimdall/internal/storage"
	"heimdall/internal/vakt"
)

// Analyzer runs HUGINN document intelligence workers.
type Analyzer struct {
	cfg      core.HuginnConfig
	store    *storage.Store
	provider Provider
	log      *slog.Logger

	// OnDocumentSaved is called after analysis is persisted (e.g. MUNINN reindex).
	OnDocumentSaved func(*storage.Document)

	cancel   context.CancelFunc
	wg       sync.WaitGroup
	inflight sync.Map // doc ID → struct{}, dedupe concurrent analysis
}

func NewAnalyzer(cfg core.HuginnConfig, store *storage.Store, provider Provider, log *slog.Logger) *Analyzer {
	return &Analyzer{
		cfg:      cfg,
		store:    store,
		provider: provider,
		log:      log.With("module", "huginn"),
	}
}

func (a *Analyzer) notifySaved(id string) {
	if a.OnDocumentSaved == nil {
		return
	}
	doc, err := a.store.Get(id)
	if err != nil || doc == nil {
		return
	}
	a.OnDocumentSaved(doc)
}

func (a *Analyzer) Name() string { return "huginn" }

func (a *Analyzer) Start(ctx context.Context) error {
	if !a.cfg.Enabled {
		a.log.Info("disabled")
		return nil
	}
	ctx, a.cancel = context.WithCancel(ctx)

	// Catch up on pending docs
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.drainPending(ctx)
	}()

	a.log.Info("started",
		"provider", a.provider.Name(),
		"text_model", a.provider.TextModel(),
		"vision_model", a.provider.VisionModel(),
	)
	return nil
}

func (a *Analyzer) Stop(ctx context.Context) error {
	if a.cancel != nil {
		a.cancel()
	}
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}
	a.log.Info("stopped")
	return nil
}

// ConsumeVakt wires VAKT ingest events into analysis jobs.
func (a *Analyzer) ConsumeVakt(ctx context.Context, events <-chan vakt.Event) {
	if !a.cfg.Enabled {
		return
	}
	workers := a.cfg.Workers
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan *storage.Document, 32)
	for i := 0; i < workers; i++ {
		a.wg.Add(1)
		go func() {
			defer a.wg.Done()
			for doc := range jobs {
				a.analyzeDocument(ctx, doc)
			}
		}()
	}

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		defer close(jobs)
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-events:
				if !ok {
					return
				}
				if ev.Document == nil || !ev.Document.NeedsAnalyze {
					continue
				}
				select {
				case jobs <- ev.Document:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
}

func (a *Analyzer) drainPending(ctx context.Context) {
	docs, err := a.store.PendingAnalysis()
	if err != nil {
		a.log.Warn("list pending failed", "err", err)
		return
	}
	for i := range docs {
		select {
		case <-ctx.Done():
			return
		default:
			d := docs[i]
			a.analyzeDocument(ctx, &d)
		}
	}
}

// AnalyzeNow runs analysis for a single document ID (API/manual trigger).
func (a *Analyzer) AnalyzeNow(ctx context.Context, id string) (*storage.AnalysisResult, error) {
	doc, err := a.store.Get(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrNotFound
	}
	return a.analyzeDocument(ctx, doc), nil
}

var ErrNotFound = errNotFound{}

type errNotFound struct{}

func (errNotFound) Error() string { return "document not found" }

func (a *Analyzer) analyzeDocument(ctx context.Context, doc *storage.Document) *storage.AnalysisResult {
	if _, loaded := a.inflight.LoadOrStore(doc.ID, struct{}{}); loaded {
		a.log.Debug("skip duplicate analysis", "id", doc.ID)
		if existing, err := a.store.Get(doc.ID); err == nil && existing != nil && existing.Analysis != nil {
			return existing.Analysis
		}
		return &storage.AnalysisResult{
			Provider: a.provider.Name(),
			Model:    a.provider.TextModel(),
			Error:    "analysis already in progress",
		}
	}
	defer a.inflight.Delete(doc.ID)

	start := time.Now()
	path := a.store.AbsPath(doc.RelativePath)
	a.log.Info("analyzing", "id", doc.ID, "path", doc.RelativePath)

	result := &storage.AnalysisResult{
		Provider:   a.provider.Name(),
		Model:      a.provider.TextModel(),
		AnalyzedAt: time.Now().UTC(),
	}

	media, err := loadMedia(path, a.cfg.MaxPages, doc.PlainText, doc.PlainTextSource)
	if err != nil {
		result.Error = err.Error()
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.notifySaved(doc.ID)
		a.log.Warn("media load failed", "id", doc.ID, "err", err)
		return result
	}

	// Persist extract/OCR text before LLM so search works even if classify times out.
	if media.Kind == "text" && strings.TrimSpace(media.Text) != "" {
		if doc.PlainText != media.Text || doc.PlainTextSource != media.Source {
			if err := a.store.SetPlainText(doc.ID, media.Text, media.Source); err == nil {
				doc.PlainText = media.Text
				doc.PlainTextSource = media.Source
				a.notifySaved(doc.ID)
			}
		}
	}

	if media.Kind == "text" {
		media.Text = a.maybeCorrectOCR(ctx, media)
	}

	raw, err := a.runAnalysis(ctx, path, media)
	if err != nil {
		result.Error = err.Error()
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.notifySaved(doc.ID)
		a.log.Warn("analysis failed", "id", doc.ID, "err", err)
		return result
	}

	parsed, err := parseAnalysis(raw)
	if err != nil {
		result.Error = err.Error()
		result.RawResponse = raw
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.notifySaved(doc.ID)
		return result
	}
	parsed.Provider = result.Provider
	parsed.Model = result.Model
	parsed.AnalyzedAt = result.AnalyzedAt
	// Prefer authoritative extracted/OCR text over model-rewritten full_text.
	if media.Kind == "text" && strings.TrimSpace(media.Text) != "" {
		parsed.FullText = media.Text
		if parsed.Error != "" {
			// Classification JSON may be truncated; keep OCR text anyway.
			parsed.Error = ""
			if parsed.DocType == "" {
				parsed.DocType = "other"
			}
		}
	}
	if isGenericTitle(parsed.Title) {
		if ft := titleFromFilename(path); ft != "" {
			parsed.Title = ft
		}
	}
	if parsed.Error != "" {
		a.log.Warn("partial parse", "id", doc.ID, "err", parsed.Error)
	}

	if err := a.store.ApplyAnalysis(doc.ID, parsed); err != nil {
		a.log.Warn("persist analysis failed", "id", doc.ID, "err", err)
	} else {
		a.notifySaved(doc.ID)
	}
	a.log.Info("analyzed", "id", doc.ID, "type", parsed.DocType, "source", media.Source, "took", time.Since(start).String())
	return parsed
}

func (a *Analyzer) runAnalysis(ctx context.Context, path string, media *mediaPayload) (string, error) {
	switch media.Kind {
	case "image":
		return a.analyzeImages(ctx, path, media)
	default:
		body, truncated := truncateForClassify(media.Text)
		note := ""
		if truncated {
			note = "\nNote: only a prefix of a large document/spreadsheet is shown for classification; Heimdall keeps the extracted text separately."
		}
		return a.provider.AnalyzeText(ctx, TextRequest{
			Prompt: analysisPrompt + "\nFilename: " + filepath.Base(path) + note,
			Body:   body,
		})
	}
}

// analyzeImages always does OCR first (vision fallback), then classifies from text.
// llama3.2-vision accepts only one image per request, so pages are OCR'd separately.
func (a *Analyzer) analyzeImages(ctx context.Context, path string, media *mediaPayload) (string, error) {
	images := media.ImagesBase64
	if len(images) == 0 {
		return "", fmt.Errorf("no images to analyze")
	}

	a.log.Info("vision OCR fallback", "path", filepath.Base(path), "pages", len(images))
	pageTexts := make([]string, 0, len(images))
	for i, img := range images {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		mime := "image/png"
		if i < len(media.MIMETypes) && media.MIMETypes[i] != "" {
			mime = media.MIMETypes[i]
		}
		raw, err := a.provider.AnalyzeVision(ctx, VisionRequest{
			Prompt:       pageOCRPrompt,
			ImagesBase64: []string{img},
			MIMETypes:    []string{mime},
		})
		if err != nil {
			return "", fmt.Errorf("page %d OCR: %w", i+1, err)
		}
		pageText := cleanupOCRText(raw)
		if parsed, err := parseAnalysis(raw); err == nil && parsed != nil && parsed.FullText != "" {
			pageText = cleanupOCRText(parsed.FullText)
		} else if ft := extractFullTextLoose(raw); ft != "" {
			pageText = cleanupOCRText(ft)
		}
		if len(images) > 1 {
			pageTexts = append(pageTexts, fmt.Sprintf("--- page %d ---\n%s", i+1, strings.TrimSpace(pageText)))
		} else {
			pageTexts = append(pageTexts, strings.TrimSpace(pageText))
		}
	}

	combined := strings.Join(pageTexts, "\n\n")
	media.Text = combined
	media.Kind = "text"
	media.Source = "pdf-vision"
	media.Text = a.maybeCorrectOCR(ctx, media)
	body, _ := truncateForClassify(media.Text)
	return a.provider.AnalyzeText(ctx, TextRequest{
		Prompt: analysisPrompt + "\nFilename: " + filepath.Base(path) + "\nNote: text was OCR'd from a scanned document.",
		Body:   body,
	})
}

func (a *Analyzer) maybeCorrectOCR(ctx context.Context, media *mediaPayload) string {
	text := strings.TrimSpace(media.Text)
	if !a.cfg.CorrectOCR || text == "" || !isOCRSource(media.Source) {
		return media.Text
	}
	body, _ := truncateForClassify(text)
	a.log.Info("correcting OCR with LLM", "source", media.Source, "chars", len(body))
	raw, err := a.provider.AnalyzeText(ctx, TextRequest{
		Prompt: ocrCorrectPrompt,
		Body:   body,
	})
	if err != nil {
		a.log.Warn("OCR correction failed, keeping raw OCR", "err", err)
		return media.Text
	}
	corrected := extractCorrectedText(raw)
	if corrected == "" {
		a.log.Warn("OCR correction returned empty, keeping raw OCR")
		return media.Text
	}
	media.Source = media.Source + "+correct"
	return cleanupOCRText(corrected)
}

func isOCRSource(source string) bool {
	switch {
	case strings.HasPrefix(source, "pdf-ocr"),
		strings.HasPrefix(source, "image-ocr"),
		strings.HasPrefix(source, "pdf-vision"),
		source == "image":
		return true
	default:
		return false
	}
}
