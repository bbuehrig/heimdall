package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"heimdall/internal/core"
	"heimdall/internal/huginn"
	"heimdall/internal/muninn"
	"heimdall/internal/storage"
	"heimdall/internal/vakt"
)

// App wires Heimdall core modules.
type App struct {
	cfg      core.Config
	log      *slog.Logger
	store    *storage.Store
	vakt     *vakt.Watcher
	huginn   *huginn.Analyzer
	muninn   *muninn.Service
	server   *http.Server
	staticFS fs.FS
}

func New(cfg core.Config, log *slog.Logger, staticFS fs.FS) (*App, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, fmt.Errorf("data dir: %w", err)
	}

	watchRoot := cfg.DataDir
	if len(cfg.Watch.Paths) > 0 {
		// If first path is absolute, use it as store root; otherwise data_dir.
		p := cfg.Watch.Paths[0]
		if filepath.IsAbs(p) {
			watchRoot = p
		} else {
			watchRoot = filepath.Join(cfg.DataDir, p)
		}
	}
	if err := os.MkdirAll(watchRoot, 0o755); err != nil {
		return nil, err
	}

	store, err := storage.New(watchRoot)
	if err != nil {
		return nil, err
	}

	watchCfg := cfg.Watch
	// When paths are relative, watcher roots are joined with store root in vakt.
	// If we already selected an absolute first path as store root, watch the whole root.
	if len(watchCfg.Paths) == 1 && filepath.IsAbs(watchCfg.Paths[0]) {
		watchCfg.Paths = nil
	}

	w := vakt.NewWatcher(watchCfg, store, log)

	var provider huginn.Provider
	switch cfg.Huginn.Provider {
	case "", "ollama":
		provider = huginn.NewOllamaProvider(cfg.Huginn.OllamaURL, cfg.Huginn.VisionModel, cfg.Huginn.Timeout.Std())
	default:
		return nil, fmt.Errorf("unknown huginn provider: %s", cfg.Huginn.Provider)
	}
	analyzer := huginn.NewAnalyzer(cfg.Huginn, store, provider, log)

	search, err := muninn.New(store, log)
	if err != nil {
		return nil, fmt.Errorf("muninn: %w", err)
	}

	a := &App{
		cfg:      cfg,
		log:      log,
		store:    store,
		vakt:     w,
		huginn:   analyzer,
		muninn:   search,
		staticFS: staticFS,
	}
	analyzer.OnDocumentSaved = search.OnDocumentUpdated
	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	if err := a.vakt.Start(ctx); err != nil {
		return err
	}
	if err := a.muninn.Start(ctx); err != nil {
		return err
	}
	if err := a.huginn.Start(ctx); err != nil {
		return err
	}

	huginnEvents := make(chan vakt.Event, 64)
	muninnEvents := make(chan vakt.Event, 64)
	go fanOutEvents(ctx, a.vakt.Events(), huginnEvents, muninnEvents)
	a.huginn.ConsumeVakt(ctx, huginnEvents)
	a.muninn.ConsumeVakt(ctx, muninnEvents)

	router := core.NewRouter(a.log, core.APIDeps{
		ListDocuments: func() (any, error) {
			return a.store.List()
		},
		SearchDocuments: func(q, pathPrefix string) (any, error) {
			return a.muninn.Search(q, muninn.Options{PathPrefix: pathPrefix})
		},
		StreamSearchDocuments: func(ctx context.Context, q, pathPrefix string, emit func(any) error) error {
			return a.muninn.StreamSearch(ctx, q, muninn.Options{PathPrefix: pathPrefix}, func(res storage.SearchResult) error {
				return emit(res)
			})
		},
		GetDocument: func(id string) (any, error) {
			return a.store.Get(id)
		},
		ListVersions: func(id string) (any, error) {
			return a.store.ListVersions(id)
		},
		AnalyzeDocument: func(ctx context.Context, id string) (any, error) {
			return a.huginn.AnalyzeNow(ctx, id)
		},
		OpenDocument: func(id string) (string, string, error) {
			doc, err := a.store.Get(id)
			if err != nil {
				return "", "", err
			}
			if doc == nil {
				return "", "", huginn.ErrNotFound
			}
			path := a.store.AbsPath(doc.RelativePath)
			if _, err := os.Stat(path); err != nil {
				return "", "", err
			}
			ct := doc.ContentType
			if ct == "" {
				ct = "application/octet-stream"
			}
			return path, ct, nil
		},
		DeleteDocument: func(id string) error {
			if err := a.store.Delete(id); err != nil {
				return err
			}
			return a.muninn.Delete(id)
		},
		HealthExtra: func() map[string]any {
			indexed, _ := a.muninn.Count()
			return map[string]any{
				"data_dir": a.cfg.DataDir,
				"watch":    a.store.Root(),
				"huginn": map[string]any{
					"enabled":     a.cfg.Huginn.Enabled,
					"provider":    a.cfg.Huginn.Provider,
					"model":       a.cfg.Huginn.VisionModel,
					"correct_ocr": a.cfg.Huginn.CorrectOCR,
				},
				"muninn": map[string]any{
					"indexed": indexed,
					"path":    a.muninn.Path(),
				},
			}
		},
		Static: a.staticFS,
	})

	a.server = &http.Server{
		Addr:              a.cfg.HTTP.Addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		a.log.Info("heimdall listening", "addr", a.cfg.HTTP.Addr, "claim", "DOCUMENT INTELLIGENCE")
		err := a.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.server.Shutdown(shutdownCtx)
		_ = a.huginn.Stop(shutdownCtx)
		_ = a.muninn.Stop(shutdownCtx)
		_ = a.vakt.Stop(shutdownCtx)
		return nil
	case err := <-errCh:
		return err
	}
}

func fanOutEvents(ctx context.Context, in <-chan vakt.Event, outs ...chan<- vakt.Event) {
	defer func() {
		for _, out := range outs {
			close(out)
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-in:
			if !ok {
				return
			}
			// Deliver independently so a slow consumer (e.g. HUGINN) cannot stall MUNINN.
			for _, out := range outs {
				out := out
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				default:
					go func() {
						select {
						case out <- ev:
						case <-ctx.Done():
						}
					}()
				}
			}
		}
	}
}
