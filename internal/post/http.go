package post

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func Mount(r chi.Router, svc *Service) {
	if svc == nil {
		r.Get("/*", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "post disabled", http.StatusNotFound)
		})
		return
	}
	r.Get("/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, svc.Status())
	})
	r.Get("/journal", func(w http.ResponseWriter, req *http.Request) {
		limit, _ := strconv.Atoi(req.URL.Query().Get("limit"))
		list, err := svc.Journal(limit)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/fetch", func(w http.ResponseWriter, _ *http.Request) {
		res, err := svc.FetchAll()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	r.Post("/rules/apply", func(w http.ResponseWriter, _ *http.Request) {
		res, err := svc.ApplyRules()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	r.Get("/settings", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, svc.Settings())
	})
	r.Get("/receipts", func(w http.ResponseWriter, _ *http.Request) {
		list, err := svc.Receipts()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Get("/receipts/{id}", func(w http.ResponseWriter, req *http.Request) {
		item, err := svc.ReceiptDetail(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	})
	r.Get("/receipts/{id}/file/{index}", func(w http.ResponseWriter, req *http.Request) {
		index, _ := strconv.Atoi(chi.URLParam(req, "index"))
		att, data, err := svc.ReceiptFile(chi.URLParam(req, "id"), index)
		if err != nil {
			writeErr(w, err)
			return
		}
		ct := attachmentContentType(att.Filename, att.ContentType, data)
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", path.Base(att.Filename)))
		if strings.HasPrefix(ct, "application/pdf") || strings.HasPrefix(ct, "image/") {
			w.Header().Set("X-Content-Type-Options", "nosniff")
		}
		_, _ = w.Write(data)
	})
	r.Post("/receipts/{id}/confirm", func(w http.ResponseWriter, req *http.Request) {
		entry, err := svc.ConfirmReceipt(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, entry)
	})
	r.Post("/receipts/{id}/reject", func(w http.ResponseWriter, req *http.Request) {
		entry, err := svc.RejectReceipt(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, entry)
	})
	r.Post("/receipts/{id}/open", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.OpenReceipt(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "opened"})
	})
	r.Post("/journal/{id}/open", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.OpenJournal(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "opened"})
	})
	r.Put("/settings", func(w http.ResponseWriter, req *http.Request) {
		var body Settings
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.SaveSettings(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
