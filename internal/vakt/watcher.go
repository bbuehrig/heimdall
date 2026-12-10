package vakt

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"heimdall/internal/core"
	"heimdall/internal/storage"
)

// Event is emitted when a document was ingested or updated.
type Event struct {
	Document *storage.Document
	NewVersion bool
	Path     string
}

// Watcher monitors directories and versions documents via storage.Store.
type Watcher struct {
	cfg    core.WatchConfig
	store  *storage.Store
	log    *slog.Logger
	events chan Event

	mu       sync.Mutex
	pending  map[string]time.Time
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func NewWatcher(cfg core.WatchConfig, store *storage.Store, log *slog.Logger) *Watcher {
	if cfg.PollInterval.Std() <= 0 {
		cfg.PollInterval = core.Duration(5 * time.Second)
	}
	if cfg.Debounce.Std() <= 0 {
		cfg.Debounce = core.Duration(1500 * time.Millisecond)
	}
	return &Watcher{
		cfg:     cfg,
		store:   store,
		log:     log.With("module", "vakt"),
		events:  make(chan Event, 64),
		pending: make(map[string]time.Time),
	}
}

func (w *Watcher) Name() string { return "vakt" }

func (w *Watcher) Events() <-chan Event { return w.events }

func (w *Watcher) Start(ctx context.Context) error {
	ctx, w.cancel = context.WithCancel(ctx)

	// Initial scan
	if err := w.scanAll(ctx); err != nil {
		w.log.Warn("initial scan incomplete", "err", err)
	}

	w.wg.Add(1)
	go w.debounceLoop(ctx)

	if w.cfg.UseFSNotify {
		if err := w.startFSNotify(ctx); err != nil {
			w.log.Warn("fsnotify unavailable, falling back to poll only", "err", err)
		}
	}

	w.wg.Add(1)
	go w.pollLoop(ctx)

	w.log.Info("started", "root", w.store.Root(), "paths", w.cfg.Paths)
	return nil
}

func (w *Watcher) Stop(ctx context.Context) error {
	if w.cancel != nil {
		w.cancel()
	}
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}
	close(w.events)
	w.log.Info("stopped")
	return nil
}

func (w *Watcher) pollLoop(ctx context.Context) {
	defer w.wg.Done()
	t := time.NewTicker(w.cfg.PollInterval.Std())
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := w.scanAll(ctx); err != nil {
				w.log.Debug("poll scan error", "err", err)
			}
		}
	}
}

func (w *Watcher) startFSNotify(ctx context.Context) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	roots := w.watchRoots()
	for _, root := range roots {
		if err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			rel, relErr := w.store.RelPath(path)
			if relErr == nil && shouldIgnore(rel, w.cfg.IgnorePatterns) {
				return filepath.SkipDir
			}
			return watcher.Add(path)
		}); err != nil {
			w.log.Warn("fsnotify walk", "root", root, "err", err)
		}
	}

	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		defer watcher.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				w.log.Debug("fsnotify error", "err", err)
			case ev, ok := <-watcher.Events:
				if !ok {
					return
				}
				if ev.Has(fsnotify.Create) || ev.Has(fsnotify.Write) || ev.Has(fsnotify.Rename) {
					info, err := os.Stat(ev.Name)
					if err == nil && info.IsDir() {
						_ = watcher.Add(ev.Name)
						continue
					}
					w.schedule(ev.Name)
				}
			}
		}
	}()
	return nil
}

func (w *Watcher) watchRoots() []string {
	if len(w.cfg.Paths) == 0 {
		return []string{w.store.Root()}
	}
	out := make([]string, 0, len(w.cfg.Paths))
	for _, p := range w.cfg.Paths {
		if filepath.IsAbs(p) {
			out = append(out, p)
			continue
		}
		out = append(out, filepath.Join(w.store.Root(), p))
	}
	return out
}

func (w *Watcher) schedule(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pending[path] = time.Now().Add(w.cfg.Debounce.Std())
}

func (w *Watcher) debounceLoop(ctx context.Context) {
	defer w.wg.Done()
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := time.Now()
			var ready []string
			w.mu.Lock()
			for path, due := range w.pending {
				if !due.After(now) {
					ready = append(ready, path)
					delete(w.pending, path)
				}
			}
			w.mu.Unlock()
			for _, path := range ready {
				w.handlePath(ctx, path)
			}
		}
	}
}

func (w *Watcher) scanAll(ctx context.Context) error {
	for _, root := range w.watchRoots() {
		if err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			rel, relErr := w.store.RelPath(path)
			if relErr != nil {
				return nil
			}
			if d.IsDir() {
				if shouldIgnore(rel, w.cfg.IgnorePatterns) {
					return filepath.SkipDir
				}
				return nil
			}
			if shouldIgnore(rel, w.cfg.IgnorePatterns) || !isSupportedDocument(path) {
				return nil
			}
			w.handlePath(ctx, path)
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func (w *Watcher) handlePath(ctx context.Context, path string) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}
	rel, err := w.store.RelPath(path)
	if err != nil || shouldIgnore(rel, w.cfg.IgnorePatterns) || !isSupportedDocument(path) {
		return
	}

	doc, changed, err := w.store.IngestFile(path)
	if err != nil {
		w.log.Warn("ingest failed", "path", path, "err", err)
		return
	}
	if !changed {
		return
	}

	w.log.Info("document ingested", "id", doc.ID, "path", doc.RelativePath, "version", doc.VersionCount)
	ev := Event{Document: doc, NewVersion: true, Path: path}
	select {
	case <-ctx.Done():
	case w.events <- ev:
	default:
		w.log.Warn("event queue full, dropping", "id", doc.ID)
	}
}
