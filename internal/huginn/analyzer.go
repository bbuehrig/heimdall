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

	// batch progress for UI: done/total across the current NeedsAnalyze wave
	batchMu    sync.Mutex
	batchDone  int
	batchTotal int

	holdMu sync.Mutex
	held   bool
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

// Provider returns the configured LLM backend.
func (a *Analyzer) Provider() Provider {
	if a == nil {
		return nil
	}
	return a.provider
}

// Hold pauses document analysis so mail classification can use the model.
func (a *Analyzer) Hold(on bool) {
	if a == nil {
		return
	}
	a.holdMu.Lock()
	a.held = on
	a.holdMu.Unlock()
}

func (a *Analyzer) waitHold(ctx context.Context) {
	if a == nil {
		return
	}
	for {
		a.holdMu.Lock()
		held := a.held
		a.holdMu.Unlock()
		if !held {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(40 * time.Millisecond):
		}
	}
}

// Stats reports in-flight analyses, queue depth, and batch done/total for the progress UI.
func (a *Analyzer) Stats() (active, pending, done, total int) {
	a.inflight.Range(func(_, _ any) bool {
		active++
		return true
	})
	docs, err := a.store.PendingAnalysis()
	if err == nil {
		pending = len(docs)
	}
	done, total = a.progressAgainst(pending, active)
	return active, pending, done, total
}

// progressAgainst tracks how many docs finished in the current analysis wave.
func (a *Analyzer) progressAgainst(pending, active int) (done, total int) {
	a.batchMu.Lock()
	defer a.batchMu.Unlock()
	if pending == 0 && active == 0 {
		a.batchDone = 0
		a.batchTotal = 0
		return 0, 0
	}
	// pending still includes in-flight docs (NeedsAnalyze cleared only after persist).
	need := a.batchDone + pending
	if need > a.batchTotal {
		a.batchTotal = need
	}
	if a.batchTotal < 1 {
		a.batchTotal = pending
	}
	return a.batchDone, a.batchTotal
}

func (a *Analyzer) noteBatchFinished() {
	a.batchMu.Lock()
	defer a.batchMu.Unlock()
	a.batchDone++
	if a.batchTotal < a.batchDone {
		a.batchTotal = a.batchDone
	}
}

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

// ReenrichNow re-applies deterministic field/type heuristics without calling the LLM.
func (a *Analyzer) ReenrichNow(id string) (*storage.AnalysisResult, error) {
	doc, err := a.store.Get(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrNotFound
	}
	return a.reenrichDocument(doc)
}

// ReenrichAll walks all stored documents and re-applies enrich heuristics.
func (a *Analyzer) ReenrichAll() (updated int, err error) {
	docs, err := a.store.List()
	if err != nil {
		return 0, err
	}
	for i := range docs {
		if _, e := a.reenrichDocument(&docs[i]); e != nil {
			continue
		}
		updated++
	}
	return updated, nil
}

func (a *Analyzer) reenrichDocument(doc *storage.Document) (*storage.AnalysisResult, error) {
	res := &storage.AnalysisResult{
		Provider:   a.provider.Name(),
		Model:      a.provider.TextModel(),
		AnalyzedAt: time.Now().UTC(),
		DocType:    doc.DocType,
		Title:      doc.Title,
		Summary:    doc.Summary,
		Tags:       append([]string(nil), doc.Tags...),
		Extracted:  map[string]string{},
		Language:   "en",
	}
	if doc.Analysis != nil {
		*res = *doc.Analysis
		res.Extracted = map[string]string{}
		for k, v := range doc.Analysis.Extracted {
			res.Extracted[k] = v
		}
		if len(res.Extracted) == 0 {
			for k, v := range doc.Extracted {
				res.Extracted[k] = v
			}
		}
	} else if doc.Extracted != nil {
		for k, v := range doc.Extracted {
			res.Extracted[k] = v
		}
	}
	path := a.store.AbsPath(doc.RelativePath)
	text := strings.TrimSpace(doc.PlainText)
	if strings.HasSuffix(strings.ToLower(doc.RelativePath), ".eml") && doc.PlainTextSource != "eml" {
		if media, err := loadMedia(path, a.cfg.MaxPages, "", ""); err == nil && media.Kind == "text" {
			text = media.Text
			_ = a.store.SetPlainText(doc.ID, media.Text, media.Source)
		}
	}
	if text == "" && doc.Analysis != nil {
		text = strings.TrimSpace(doc.Analysis.FullText)
	}
	if text == "" {
		if media, err := loadMedia(path, a.cfg.MaxPages, "", ""); err == nil && media.Kind == "text" {
			text = media.Text
		}
	}
	if text != "" {
		res.FullText = text
	}
	enrichAnalysis(res, text, doc.RelativePath)
	if err := a.store.ApplyAnalysis(doc.ID, res); err != nil {
		return res, err
	}
	a.notifySaved(doc.ID)
	return res, nil
}

var ErrNotFound = errNotFound{}

type errNotFound struct{}

func (errNotFound) Error() string { return "document not found" }

func (a *Analyzer) analyzeDocument(ctx context.Context, doc *storage.Document) *storage.AnalysisResult {
	a.waitHold(ctx)
	if ctx.Err() != nil {
		return &storage.AnalysisResult{Error: ctx.Err().Error()}
	}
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
	defer func() {
		a.inflight.Delete(doc.ID)
		// Count toward batch progress only when the doc left the NeedsAnalyze queue.
		if d, err := a.store.Get(doc.ID); err == nil && d != nil && !d.NeedsAnalyze {
			a.noteBatchFinished()
		}
	}()

	start := time.Now()
	path := a.store.AbsPath(doc.RelativePath)
	a.log.Info("analyzing", "id", doc.ID, "path", doc.RelativePath)

	result := &storage.AnalysisResult{
		Provider:   a.provider.Name(),
		Model:      a.provider.TextModel(),
		AnalyzedAt: time.Now().UTC(),
	}

	// Skip website/decorative assets — they drown the queue and invent bogus types.
	if isNonDocumentAsset(doc.RelativePath) {
		skipped := &storage.AnalysisResult{
			Provider:   result.Provider,
			Model:      result.Model,
			AnalyzedAt: result.AnalyzedAt,
			DocType:    "other",
			Title:      titleFromFilename(path),
			Summary:    "Skipped non-document asset (website/media).",
			Language:   "und",
			Confidence: 0.99,
			Extracted:  map[string]string{},
		}
		if err := a.store.ApplyAnalysis(doc.ID, skipped); err != nil {
			a.log.Warn("persist skip failed", "id", doc.ID, "err", err)
		} else {
			a.notifySaved(doc.ID)
		}
		a.log.Info("skipped asset", "id", doc.ID, "path", doc.RelativePath, "took", time.Since(start).String())
		return skipped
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

	raw, err := a.runAnalysis(ctx, path, media, false)
	if err != nil {
		result.Error = err.Error()
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.notifySaved(doc.ID)
		a.log.Warn("analysis failed", "id", doc.ID, "err", err)
		return result
	}

	parsed := a.finishParse(raw, path, media)
	if needsClassifyRetry(parsed) && media.Kind == "text" && strings.TrimSpace(media.Text) != "" {
		a.log.Info("retrying classification", "id", doc.ID, "type", parsed.DocType, "confidence", parsed.Confidence)
		if raw2, err2 := a.runAnalysis(ctx, path, media, true); err2 == nil {
			parsed2 := a.finishParse(raw2, path, media)
			parsed = preferAnalysis(parsed, parsed2)
		} else {
			a.log.Warn("classification retry failed", "id", doc.ID, "err", err2)
		}
	}
	parsed.Provider = result.Provider
	parsed.Model = result.Model
	parsed.AnalyzedAt = result.AnalyzedAt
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

func (a *Analyzer) finishParse(raw, path string, media *mediaPayload) *storage.AnalysisResult {
	parsed, _ := parseAnalysis(raw)
	if parsed == nil {
		parsed = &storage.AnalysisResult{RawResponse: raw, Error: "empty parse"}
	}
	// Prefer authoritative extracted/OCR text over model-rewritten full_text.
	if media != nil && media.Kind == "text" && strings.TrimSpace(media.Text) != "" {
		parsed.FullText = media.Text
		if parsed.Error != "" {
			parsed.Error = ""
			if parsed.DocType == "" {
				parsed.DocType = "other"
			}
		}
	}
	text := ""
	if media != nil {
		text = media.Text
	}
	enrichAnalysis(parsed, text, path)
	if isGenericTitle(parsed.Title) {
		if ft := titleFromFilename(path); ft != "" {
			parsed.Title = ft
		}
	}
	return parsed
}

func (a *Analyzer) runAnalysis(ctx context.Context, path string, media *mediaPayload, retry bool) (string, error) {
	switch media.Kind {
	case "image":
		return a.analyzeImages(ctx, path, media)
	default:
		body, truncated := truncateForClassify(media.Text)
		note := ""
		if truncated {
			note = "\nNote: only a prefix of a large document/spreadsheet is shown for classification; Heimdall keeps the extracted text separately."
		}
		prompt := analysisPrompt + "\nFilename: " + filepath.Base(path) + note
		if retry {
			prompt += classifyRetryHint
		}
		return a.provider.AnalyzeText(ctx, TextRequest{
			Prompt: prompt,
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
