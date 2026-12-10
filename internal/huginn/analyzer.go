package huginn

import (
	"context"
	"log/slog"
	"path/filepath"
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

	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewAnalyzer(cfg core.HuginnConfig, store *storage.Store, provider Provider, log *slog.Logger) *Analyzer {
	return &Analyzer{
		cfg:      cfg,
		store:    store,
		provider: provider,
		log:      log.With("module", "huginn"),
	}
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

	a.log.Info("started", "provider", a.provider.Name(), "model", a.provider.Model())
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
	start := time.Now()
	path := a.store.AbsPath(doc.RelativePath)
	a.log.Info("analyzing", "id", doc.ID, "path", doc.RelativePath)

	result := &storage.AnalysisResult{
		Provider:   a.provider.Name(),
		Model:      a.provider.Model(),
		AnalyzedAt: time.Now().UTC(),
	}

	media, err := loadMedia(path, a.cfg.MaxPages)
	if err != nil {
		result.Error = err.Error()
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.log.Warn("media load failed", "id", doc.ID, "err", err)
		return result
	}

	var raw string
	switch media.Kind {
	case "image":
		raw, err = a.provider.AnalyzeVision(ctx, VisionRequest{
			Prompt:       analysisPrompt,
			ImagesBase64: media.ImagesBase64,
			MIMETypes:    media.MIMETypes,
		})
	default:
		raw, err = a.provider.AnalyzeText(ctx, TextRequest{
			Prompt: analysisPrompt + "\nFilename: " + filepath.Base(path),
			Body:   media.Text,
		})
	}
	if err != nil {
		result.Error = err.Error()
		_ = a.store.ApplyAnalysis(doc.ID, result)
		a.log.Warn("analysis failed", "id", doc.ID, "err", err)
		return result
	}

	parsed, err := parseAnalysis(raw)
	if err != nil {
		result.Error = err.Error()
		result.RawResponse = raw
		_ = a.store.ApplyAnalysis(doc.ID, result)
		return result
	}
	parsed.Provider = result.Provider
	parsed.Model = result.Model
	parsed.AnalyzedAt = result.AnalyzedAt
	if parsed.Error != "" {
		// keep partial data but flag for retry optionally
		a.log.Warn("partial parse", "id", doc.ID, "err", parsed.Error)
	}

	if err := a.store.ApplyAnalysis(doc.ID, parsed); err != nil {
		a.log.Warn("persist analysis failed", "id", doc.ID, "err", err)
	}
	a.log.Info("analyzed", "id", doc.ID, "type", parsed.DocType, "took", time.Since(start).String())
	return parsed
}
