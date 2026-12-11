package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"heimdall/internal/version"
)

// APIDeps are handlers wired by the application bootstrap.
type APIDeps struct {
	ListDocuments   func() (any, error)
	SearchDocuments func(q, pathPrefix string) (any, error)
	GetDocument     func(id string) (any, error)
	ListVersions    func(id string) (any, error)
	AnalyzeDocument func(ctx context.Context, id string) (any, error)
	OpenDocument    func(id string) (path string, contentType string, err error)
	DeleteDocument  func(id string) error
	HealthExtra     func() map[string]any
	Static          fs.FS
}

func NewRouter(log *slog.Logger, deps APIDeps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(120 * time.Second))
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
		docs, err := deps.ListDocuments()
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

	r.Post("/api/documents/{id}/analyze", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		res, err := deps.AnalyzeDocument(req.Context(), id)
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
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filepath.Base(path)))
		http.ServeFile(w, req, path)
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

	if deps.Static != nil {
		fileServer := http.FileServer(http.FS(deps.Static))
		r.Handle("/*", fileServer)
	}

	return r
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
	if err.Error() == "document not found" {
		status = http.StatusNotFound
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
