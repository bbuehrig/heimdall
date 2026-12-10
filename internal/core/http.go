package core

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"heimdall/internal/version"
)

// APIDeps are handlers wired by the application bootstrap.
type APIDeps struct {
	ListDocuments    func() (any, error)
	GetDocument      func(id string) (any, error)
	ListVersions     func(id string) (any, error)
	AnalyzeDocument  func(ctx context.Context, id string) (any, error)
	HealthExtra      func() map[string]any
	Static           fs.FS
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
			"claim":   "LOCAL DOCUMENT INTELLIGENCE",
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
