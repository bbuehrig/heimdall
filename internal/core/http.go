package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"heimdall/internal/docsapi"
	"heimdall/internal/version"
)

// APIDeps are handlers wired by the application bootstrap.
type APIDeps struct {
	// ListDocuments returns documents; archived query is "", "0", "1", or "all".
	ListDocuments   func(archived string) (any, error)
	SearchDocuments func(q, pathPrefix string) (any, error)
	// StreamSearchDocuments emits NDJSON SearchResult chunks (partial then done).
	StreamSearchDocuments func(ctx context.Context, q, pathPrefix string, emit func(any) error) error
	GetDocument           func(id string) (any, error)
	ListVersions          func(id string) (any, error)
	AnalyzeDocument       func(ctx context.Context, id string) (any, error)
	// EnrichDocument re-applies HUGINN heuristics without an LLM call.
	EnrichDocument func(id string) (any, error)
	// EnrichAllDocuments batch-reapplies heuristics across the store.
	EnrichAllDocuments func() (any, error)
	OpenDocument       func(id string) (path string, contentType string, err error)
	// OpenVersion serves an immutable snapshot (1-based version number).
	OpenVersion func(id string, number int) (path string, contentType string, err error)
	// LaunchVersion opens a temp copy of a snapshot in the host editor.
	LaunchVersion func(id string, number int) (any, error)
	// RestoreVersion writes a snapshot back onto the working file.
	RestoreVersion func(id string, number int) (any, error)
	// RevealDocument opens the working file in the host file manager (Finder/Explorer).
	RevealDocument func(id string) (path string, err error)
	// LaunchDocument opens the working file with a host editor (Word/LibreOffice/…).
	// Return value is typically osopen.Result (path, app, optional warning).
	LaunchDocument func(id string) (any, error)
	DeleteDocument func(id string) error
	// ArchiveDocument soft-flags + optionally moves the file under Archiv/.
	ArchiveDocument func(id string) (any, error)
	// UnarchiveDocument restores an archived document.
	UnarchiveDocument func(id string) (any, error)
	// PreviewArchiveRules lists docs matching configured age/type rules (dry-run).
	PreviewArchiveRules func() (any, error)
	// ApplyArchiveRules archives all docs matching configured rules.
	ApplyArchiveRules func() (any, error)
	// GetArchiveSettings returns effective archive admin settings.
	GetArchiveSettings func() (any, error)
	// SaveArchiveSettings persists archive admin settings (UI / file override).
	SaveArchiveSettings func(body any) (any, error)
	// GetSMTPSettings returns global outbound mail settings (password omitted).
	GetSMTPSettings func() (any, error)
	// SaveSMTPSettings persists global SMTP settings.
	SaveSMTPSettings func(body any) (any, error)
	// MountSkald registers /api/skald/* routes on the given sub-router.
	MountSkald func(r chi.Router)
	// MountPost registers /api/post/* routes on the given sub-router.
	MountPost   func(r chi.Router)
	HealthExtra func() map[string]any
	Static      fs.FS
	// Docs is the embedded user-guide filesystem (English + German markdown).
	Docs fs.FS
}

func NewRouter(log *slog.Logger, deps APIDeps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	// Context deadline only — chi's Timeout middleware buffers the full response
	// and breaks NDJSON streaming for /api/search/stream.
	r.Use(softTimeout(120 * time.Second))
	r.Use(requestLogger(log))

	r.Get("/api/health", func(w http.ResponseWriter, req *http.Request) {
		payload := map[string]any{
			"status":  "ok",
			"service": "heimdall",
			"claim":   "DOCUMENT INTELLIGENCE",
			"version": version.Version,
		}
		if deps.HealthExtra != nil {
			for k, v := range deps.HealthExtra() {
				payload[k] = v
			}
		}
		writeJSON(w, http.StatusOK, payload)
	})

	r.Get("/api/documents", func(w http.ResponseWriter, req *http.Request) {
		if deps.ListDocuments == nil {
			http.Error(w, "list not configured", http.StatusNotImplemented)
			return
		}
		docs, err := deps.ListDocuments(req.URL.Query().Get("archived"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, docs)
	})

	r.Get("/api/search", func(w http.ResponseWriter, req *http.Request) {
		if deps.SearchDocuments == nil {
			http.Error(w, "search not configured", http.StatusNotImplemented)
			return
		}
		q := req.URL.Query().Get("q")
		pathPrefix := req.URL.Query().Get("path_prefix")
		res, err := deps.SearchDocuments(q, pathPrefix)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Get("/api/search/stream", func(w http.ResponseWriter, req *http.Request) {
		if deps.StreamSearchDocuments == nil {
			http.Error(w, "stream search not configured", http.StatusNotImplemented)
			return
		}
		q := req.URL.Query().Get("q")
		pathPrefix := req.URL.Query().Get("path_prefix")
		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-transform")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		enc := json.NewEncoder(w)
		flush := func() {
			if flusher != nil {
				flusher.Flush()
			}
			if rc := http.NewResponseController(w); rc != nil {
				_ = rc.Flush()
			}
		}
		err := deps.StreamSearchDocuments(req.Context(), q, pathPrefix, func(chunk any) error {
			if err := enc.Encode(chunk); err != nil {
				return err
			}
			flush()
			return nil
		})
		if err != nil {
			// Headers may already be sent; best-effort trailing error line.
			_ = enc.Encode(map[string]any{"error": err.Error(), "partial": false, "phase": "error"})
			flush()
		}
	})

	r.Get("/api/documents/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		doc, err := deps.GetDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		if doc == nil {
			http.NotFound(w, req)
			return
		}
		writeJSON(w, http.StatusOK, doc)
	})

	r.Get("/api/documents/{id}/versions", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		vers, err := deps.ListVersions(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, vers)
	})

	r.Get("/api/documents/{id}/versions/{n}/file", func(w http.ResponseWriter, req *http.Request) {
		if deps.OpenVersion == nil {
			http.NotFound(w, req)
			return
		}
		n, err := strconv.Atoi(chi.URLParam(req, "n"))
		if err != nil || n < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid version number"})
			return
		}
		id := chi.URLParam(req, "id")
		path, contentType, err := deps.OpenVersion(id, n)
		if err != nil {
			writeErr(w, err)
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(path)))
		http.ServeFile(w, req, path)
	})

	r.Post("/api/documents/{id}/versions/{n}/launch", func(w http.ResponseWriter, req *http.Request) {
		if deps.LaunchVersion == nil {
			http.Error(w, "launch version not configured", http.StatusNotImplemented)
			return
		}
		n, err := strconv.Atoi(chi.URLParam(req, "n"))
		if err != nil || n < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid version number"})
			return
		}
		res, err := deps.LaunchVersion(chi.URLParam(req, "id"), n)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
	})

	r.Post("/api/documents/{id}/versions/{n}/restore", func(w http.ResponseWriter, req *http.Request) {
		if deps.RestoreVersion == nil {
			http.Error(w, "restore not configured", http.StatusNotImplemented)
			return
		}
		n, err := strconv.Atoi(chi.URLParam(req, "n"))
		if err != nil || n < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid version number"})
			return
		}
		doc, err := deps.RestoreVersion(chi.URLParam(req, "id"), n)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "document": doc})
	})

	r.Post("/api/documents/{id}/analyze", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		if req.URL.Query().Get("enrich") == "1" || req.URL.Query().Get("mode") == "enrich" {
			if deps.EnrichDocument == nil {
				http.Error(w, "enrich not configured", http.StatusNotImplemented)
				return
			}
			res, err := deps.EnrichDocument(id)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
			return
		}
		res, err := deps.AnalyzeDocument(req.Context(), id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Get("/api/docs", func(w http.ResponseWriter, req *http.Request) {
		if deps.Docs == nil {
			http.Error(w, "docs not available", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"guides": docsapi.List()})
	})

	r.Get("/api/docs/{lang}", func(w http.ResponseWriter, req *http.Request) {
		if deps.Docs == nil {
			http.Error(w, "docs not available", http.StatusNotFound)
			return
		}
		guide, err := docsapi.Load(deps.Docs, chi.URLParam(req, "lang"))
		if err != nil {
			http.Error(w, "guide not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, guide)
	})

	r.Post("/api/huginn/reenrich", func(w http.ResponseWriter, req *http.Request) {
		if deps.EnrichAllDocuments == nil {
			http.Error(w, "enrich not configured", http.StatusNotImplemented)
			return
		}
		res, err := deps.EnrichAllDocuments()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Get("/api/documents/{id}/file", func(w http.ResponseWriter, req *http.Request) {
		if deps.OpenDocument == nil {
			http.NotFound(w, req)
			return
		}
		id := chi.URLParam(req, "id")
		path, contentType, err := deps.OpenDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(path)))
		http.ServeFile(w, req, path)
	})

	r.Post("/api/documents/{id}/reveal", func(w http.ResponseWriter, req *http.Request) {
		if deps.RevealDocument == nil {
			http.Error(w, "reveal not configured", http.StatusNotImplemented)
			return
		}
		id := chi.URLParam(req, "id")
		path, err := deps.RevealDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path})
	})

	r.Post("/api/documents/{id}/launch", func(w http.ResponseWriter, req *http.Request) {
		if deps.LaunchDocument == nil {
			http.Error(w, "launch not configured", http.StatusNotImplemented)
			return
		}
		id := chi.URLParam(req, "id")
		res, err := deps.LaunchDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
	})

	r.Get("/api/settings/archive", func(w http.ResponseWriter, req *http.Request) {
		if deps.GetArchiveSettings == nil {
			http.Error(w, "archive settings not configured", http.StatusNotImplemented)
			return
		}
		res, err := deps.GetArchiveSettings()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Put("/api/settings/archive", func(w http.ResponseWriter, req *http.Request) {
		if deps.SaveArchiveSettings == nil {
			http.Error(w, "archive settings not configured", http.StatusNotImplemented)
			return
		}
		var body any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		res, err := deps.SaveArchiveSettings(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Get("/api/settings/smtp", func(w http.ResponseWriter, req *http.Request) {
		if deps.GetSMTPSettings == nil {
			http.Error(w, "smtp settings not configured", http.StatusNotImplemented)
			return
		}
		res, err := deps.GetSMTPSettings()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Put("/api/settings/smtp", func(w http.ResponseWriter, req *http.Request) {
		if deps.SaveSMTPSettings == nil {
			http.Error(w, "smtp settings not configured", http.StatusNotImplemented)
			return
		}
		var body any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		res, err := deps.SaveSMTPSettings(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Get("/api/muninn/archive-rules/preview", func(w http.ResponseWriter, req *http.Request) {
		if deps.PreviewArchiveRules == nil {
			http.Error(w, "archive rules not configured", http.StatusNotImplemented)
			return
		}
		res, err := deps.PreviewArchiveRules()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Post("/api/muninn/archive-rules/apply", func(w http.ResponseWriter, req *http.Request) {
		if deps.ApplyArchiveRules == nil {
			http.Error(w, "archive rules not configured", http.StatusNotImplemented)
			return
		}
		res, err := deps.ApplyArchiveRules()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	r.Post("/api/documents/{id}/archive", func(w http.ResponseWriter, req *http.Request) {
		if deps.ArchiveDocument == nil {
			http.Error(w, "archive not configured", http.StatusNotImplemented)
			return
		}
		id := chi.URLParam(req, "id")
		doc, err := deps.ArchiveDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, doc)
	})

	r.Post("/api/documents/{id}/unarchive", func(w http.ResponseWriter, req *http.Request) {
		if deps.UnarchiveDocument == nil {
			http.Error(w, "unarchive not configured", http.StatusNotImplemented)
			return
		}
		id := chi.URLParam(req, "id")
		doc, err := deps.UnarchiveDocument(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, doc)
	})

	r.Delete("/api/documents/{id}", func(w http.ResponseWriter, req *http.Request) {
		if deps.DeleteDocument == nil {
			http.Error(w, "delete not configured", http.StatusNotImplemented)
			return
		}
		id := chi.URLParam(req, "id")
		if err := deps.DeleteDocument(id); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
	})

	if deps.MountSkald != nil {
		r.Route("/api/skald", deps.MountSkald)
	}
	if deps.MountPost != nil {
		r.Route("/api/post", deps.MountPost)
	}

	if deps.Docs != nil {
		// Serve handbook screenshots and markdown trees at /docs/...
		r.Handle("/docs/*", http.StripPrefix("/docs/", http.FileServer(http.FS(deps.Docs))))
	}

	if deps.Static != nil {
		fileServer := http.FileServer(http.FS(deps.Static))
		r.Handle("/*", fileServer)
	}

	return r
}

// softTimeout cancels the request context after d without buffering the response body.
func softTimeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			log.Debug("http",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"took", time.Since(start).String(),
			)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := err.Error()
	switch {
	case msg == "document not found", msg == "version not found",
		strings.Contains(msg, "skald: not found"):
		status = http.StatusNotFound
	case strings.Contains(msg, "skald: validation"),
		strings.Contains(msg, "skald: invalid status"),
		strings.Contains(msg, "skald: invoice is immutable"),
		strings.Contains(msg, "skald: not configured"):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": msg})
}
