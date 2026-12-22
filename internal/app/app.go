package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"heimdall/internal/core"
	"heimdall/internal/huginn"
	"heimdall/internal/muninn"
	"heimdall/internal/osopen"
	"heimdall/internal/post"
	"heimdall/internal/skald"
	"heimdall/internal/storage"
	"heimdall/internal/vakt"
)

// App wires Heimdall core modules.
type App struct {
	cfg        core.Config
	log        *slog.Logger
	store      *storage.Store
	vakt       *vakt.Watcher
	huginn     *huginn.Analyzer
	muninn     *muninn.Service
	skald      *skald.Service
	post       *post.Service
	server     *http.Server
	staticFS   fs.FS
	docsFS     fs.FS
	settingsMu sync.RWMutex // guards Muninn archive settings mutated via UI
	smtpSource string
}

func New(cfg core.Config, log *slog.Logger, staticFS, docsFS fs.FS) (*App, error) {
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
	store.SetArchiveDir(cfg.Muninn.ArchiveDir)

	watchCfg := cfg.Watch
	// When paths are relative, watcher roots are joined with store root in vakt.
	// If we already selected an absolute first path as store root, watch the whole root.
	if len(watchCfg.Paths) == 1 && filepath.IsAbs(watchCfg.Paths[0]) {
		watchCfg.Paths = nil
	}

	w := vakt.NewWatcher(watchCfg, store, log)

	var provider huginn.Provider
	switch strings.ToLower(strings.TrimSpace(cfg.Huginn.Provider)) {
	case "", "ollama":
		provider = huginn.NewOllamaProvider(
			cfg.Huginn.OllamaURL,
			cfg.Huginn.VisionModel,
			cfg.Huginn.TextModel,
			cfg.Huginn.Timeout.Std(),
		)
	case "kronk":
		provider = huginn.NewKronkProvider(
			cfg.Huginn.KronkURL,
			cfg.Huginn.KronkAPIKey,
			cfg.Huginn.VisionModel,
			cfg.Huginn.TextModel,
			cfg.Huginn.Timeout.Std(),
		)
	default:
		return nil, fmt.Errorf("unknown huginn provider: %s", cfg.Huginn.Provider)
	}
	analyzer := huginn.NewAnalyzer(cfg.Huginn, store, provider, log)

	search, err := muninn.New(store, log)
	if err != nil {
		return nil, fmt.Errorf("muninn: %w", err)
	}

	var skaldSvc *skald.Service
	if cfg.Skald.Enabled {
		skaldSvc, err = skald.New(skald.Config{
			Enabled:   cfg.Skald.Enabled,
			OutputDir: cfg.Skald.OutputDir,
			SMTP: skald.SMTPConfig{
				Host:     cfg.Skald.SMTP.Host,
				Port:     cfg.Skald.SMTP.Port,
				User:     cfg.Skald.SMTP.User,
				Password: cfg.Skald.SMTP.Password,
				From:     cfg.Skald.SMTP.From,
				FromName: cfg.Skald.SMTP.FromName,
			},
		}, store.MetaRoot(), store.Root(), log)
		if err != nil {
			return nil, fmt.Errorf("skald: %w", err)
		}
	}

	postSvc, err := post.New(store.MetaRoot(), store.Root(), log)
	if err != nil {
		return nil, fmt.Errorf("post: %w", err)
	}
	if cfg.Huginn.Enabled && analyzer != nil {
		postSvc.SetAnalyzer(post.HuginnAnalyze(analyzer.Provider()))
		postSvc.SetHold(analyzer.Hold)
	}

	a := &App{
		cfg:      cfg,
		log:      log,
		store:    store,
		vakt:     w,
		huginn:   analyzer,
		muninn:   search,
		skald:    skaldSvc,
		post:     postSvc,
		staticFS: staticFS,
		docsFS:   docsFS,
	}
	a.loadSMTPSettings()
	analyzer.OnDocumentSaved = search.OnDocumentUpdated
	a.loadArchiveSettingsOverride()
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
		ListDocuments: func(archived string) (any, error) {
			switch strings.ToLower(strings.TrimSpace(archived)) {
			case "1", "true", "yes", "only":
				return a.store.ListArchived()
			case "all":
				return a.store.List()
			default:
				return a.store.ListActive()
			}
		},
		SearchDocuments: func(q, pathPrefix string) (any, error) {
			res, err := a.muninn.Search(q, muninn.Options{PathPrefix: pathPrefix})
			if err != nil {
				return nil, err
			}
			return a.mergeSkaldSearch(q, pathPrefix, res), nil
		},
		StreamSearchDocuments: func(ctx context.Context, q, pathPrefix string, emit func(any) error) error {
			skaldHits := a.skaldSearchHits(q, pathPrefix)
			return a.muninn.StreamSearch(ctx, q, muninn.Options{PathPrefix: pathPrefix}, func(res storage.SearchResult) error {
				return emit(a.mergeSkaldHits(res, skaldHits))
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
		EnrichDocument: func(id string) (any, error) {
			return a.huginn.ReenrichNow(id)
		},
		EnrichAllDocuments: func() (any, error) {
			n, err := a.huginn.ReenrichAll()
			if err != nil {
				return nil, err
			}
			return map[string]any{"updated": n}, nil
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
		OpenVersion: func(id string, number int) (string, string, error) {
			path, ver, err := a.store.VersionSnapshot(id, number)
			if err != nil {
				return "", "", err
			}
			doc, err := a.store.Get(id)
			if err != nil {
				return "", "", err
			}
			ct := "application/octet-stream"
			if doc != nil && doc.ContentType != "" {
				ct = doc.ContentType
			} else {
				ct = storage.ContentTypeForPath(ver.FileName)
			}
			return path, ct, nil
		},
		LaunchVersion: func(id string, number int) (any, error) {
			snap, ver, err := a.store.VersionSnapshot(id, number)
			if err != nil {
				return nil, err
			}
			doc, err := a.store.Get(id)
			if err != nil {
				return nil, err
			}
			base := "document"
			if doc != nil && doc.FileName != "" {
				base = doc.FileName
			}
			ext := filepath.Ext(ver.FileName)
			if ext == "" {
				ext = filepath.Ext(base)
			}
			idShort := id
			if len(idShort) > 8 {
				idShort = idShort[:8]
			}
			tmp := filepath.Join(os.TempDir(), fmt.Sprintf("heimdall-%s-v%d%s", idShort, number, ext))
			if err := copyFileLocal(snap, tmp); err != nil {
				return nil, err
			}
			res, err := osopen.Open(tmp)
			if err != nil {
				return res, err
			}
			res.Path = tmp
			// UI localizes this via versionCopyHint; keep a stable English marker.
			if res.Warning == "" {
				res.Warning = fmt.Sprintf("historical_copy:%d", number)
			}
			return res, nil
		},
		RestoreVersion: func(id string, number int) (any, error) {
			doc, err := a.store.RestoreVersion(id, number)
			if err != nil {
				return nil, err
			}
			if a.muninn != nil && doc != nil {
				_ = a.muninn.Upsert(doc)
			}
			return doc, nil
		},
		RevealDocument: func(id string) (string, error) {
			doc, err := a.store.Get(id)
			if err != nil {
				return "", err
			}
			if doc == nil {
				return "", huginn.ErrNotFound
			}
			path := a.store.AbsPath(doc.RelativePath)
			if err := osopen.RevealOrOpenDir(path); err != nil {
				return path, err
			}
			return path, nil
		},
		LaunchDocument: func(id string) (any, error) {
			doc, err := a.store.Get(id)
			if err != nil {
				return nil, err
			}
			if doc == nil {
				return nil, huginn.ErrNotFound
			}
			path := a.store.AbsPath(doc.RelativePath)
			res, err := osopen.Open(path)
			if err != nil {
				return res, err
			}
			return res, nil
		},
		DeleteDocument: func(id string) error {
			if err := a.store.Delete(id); err != nil {
				return err
			}
			return a.muninn.Delete(id)
		},
		ArchiveDocument: func(id string) (any, error) {
			doc, err := a.store.Archive(id)
			if err != nil {
				return nil, err
			}
			if a.muninn != nil && doc != nil {
				_ = a.muninn.Upsert(doc)
			}
			return doc, nil
		},
		UnarchiveDocument: func(id string) (any, error) {
			doc, err := a.store.Unarchive(id)
			if err != nil {
				return nil, err
			}
			if a.muninn != nil && doc != nil {
				_ = a.muninn.Upsert(doc)
			}
			return doc, nil
		},
		PreviewArchiveRules: func() (any, error) {
			return a.muninn.PreviewArchiveRules(a.snapshotArchiveRules())
		},
		ApplyArchiveRules: func() (any, error) {
			return a.muninn.ApplyArchiveRules(a.snapshotArchiveRules())
		},
		GetArchiveSettings: func() (any, error) {
			return a.GetArchiveSettings(), nil
		},
		SaveArchiveSettings: func(body any) (any, error) {
			raw, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			var dto ArchiveSettingsDTO
			if err := json.Unmarshal(raw, &dto); err != nil {
				return nil, err
			}
			return a.SaveArchiveSettings(dto)
		},
		GetSMTPSettings: func() (any, error) {
			return a.GetSMTPSettings(), nil
		},
		SaveSMTPSettings: func(body any) (any, error) {
			raw, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			var dto SMTPSettingsDTO
			if err := json.Unmarshal(raw, &dto); err != nil {
				return nil, err
			}
			return a.SaveSMTPSettings(dto)
		},
		MountSkald: func(r chi.Router) {
			skald.Mount(r, a.skald)
		},
		MountPost: func(r chi.Router) {
			post.Mount(r, a.post)
		},
		HealthExtra: func() map[string]any {
			indexed, _ := a.muninn.Count()
			active, pending, done, total := a.huginn.Stats()
			s := a.GetArchiveSettings()
			extra := map[string]any{
				"data_dir": a.cfg.DataDir,
				"watch":    a.store.Root(),
				"os":       runtime.GOOS,
				"huginn": map[string]any{
					"enabled":      a.cfg.Huginn.Enabled,
					"provider":     a.cfg.Huginn.Provider,
					"vision_model": a.cfg.Huginn.VisionModel,
					"text_model":   a.cfg.Huginn.TextModel,
					"correct_ocr":  a.cfg.Huginn.CorrectOCR,
					"active":       active,
					"pending":      pending,
					"done":         done,
					"total":        total,
				},
				"muninn": map[string]any{
					"indexed":             indexed,
					"path":                a.muninn.Path(),
					"archive_dir":         s.ArchiveDir,
					"auto_archive":        s.AutoArchive,
					"archive_rules_count": len(s.ArchiveRules),
				},
			}
			if a.skald != nil {
				extra["skald"] = map[string]any{
					"enabled":         a.skald.Enabled(),
					"output_dir":      a.skald.Config().OutputDir,
					"smtp_configured": a.skald.SMTPConfigured(),
				}
			} else {
				extra["skald"] = map[string]any{"enabled": false}
			}
			return extra
		},
		Static: a.staticFS,
		Docs:   a.docsFS,
	})

	a.server = &http.Server{
		Addr:              a.cfg.HTTP.Addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go a.runAutoArchive(ctx)
	if a.post != nil {
		a.post.Start(ctx)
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

func (a *App) runAutoArchive(ctx context.Context) {
	// Poll settings so UI toggles take effect without restart.
	timer := time.NewTimer(2 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			enabled, every := a.snapshotAutoArchive()
			rules := a.snapshotArchiveRules()
			if !enabled || len(rules) == 0 {
				timer.Reset(time.Minute)
				continue
			}
			if every <= 0 {
				every = 24 * time.Hour
			}
			res, err := a.muninn.ApplyArchiveRules(rules)
			if err != nil {
				a.log.Warn("auto-archive failed", "err", err)
			} else if res.Archived > 0 || res.Matched > 0 {
				a.log.Info("auto-archive", "matched", res.Matched, "archived", res.Archived, "errors", len(res.Errors))
			}
			timer.Reset(every)
		}
	}
}

func copyFileLocal(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func (a *App) skaldSearchHits(q, pathPrefix string) []storage.SearchHit {
	if a.skald == nil || !a.skald.Enabled() {
		return nil
	}
	if strings.TrimSpace(pathPrefix) != "" {
		return nil // folder-scoped search stays document-only
	}
	hits, err := a.skald.Search(q)
	if err != nil {
		a.log.Warn("skald search failed", "err", err)
		return nil
	}
	return hits
}

func (a *App) mergeSkaldSearch(q, pathPrefix string, res storage.SearchResult) storage.SearchResult {
	return a.mergeSkaldHits(res, a.skaldSearchHits(q, pathPrefix))
}

func (a *App) mergeSkaldHits(res storage.SearchResult, skaldHits []storage.SearchHit) storage.SearchResult {
	if len(skaldHits) == 0 {
		return res
	}
	merged := make([]storage.SearchHit, 0, len(skaldHits)+len(res.Hits))
	merged = append(merged, skaldHits...)
	merged = append(merged, res.Hits...)
	res.Hits = merged
	res.Total = len(merged)
	return res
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
