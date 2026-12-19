package skald

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// Mount registers SKALD API routes on r (expected base path /api/skald).
func Mount(r chi.Router, svc *Service) {
	if svc == nil {
		r.Get("/*", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "skald disabled", http.StatusNotFound)
		})
		return
	}

	r.Get("/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled":         svc.Enabled(),
			"output_dir":      svc.EffectiveOutputDir(),
			"smtp_configured": svc.SMTPConfigured(),
		})
	})
	r.Get("/settings", func(w http.ResponseWriter, _ *http.Request) {
		v, err := svc.GetSettings()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/settings", func(w http.ResponseWriter, req *http.Request) {
		var body ModuleSettings
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		if err := svc.SaveSettings(body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.GetSettings()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})

	r.Post("/import/csv/customers", func(w http.ResponseWriter, req *http.Request) {
		data, err := readUploadCSV(req)
		if err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.ImportCustomersCSV(data)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/import/csv/articles", func(w http.ResponseWriter, req *http.Request) {
		data, err := readUploadCSV(req)
		if err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.ImportArticlesCSV(data)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/seller", func(w http.ResponseWriter, _ *http.Request) {
		v, err := svc.GetSeller()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/seller", func(w http.ResponseWriter, req *http.Request) {
		var body Seller
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		if err := svc.SaveSeller(body); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, body)
	})

	r.Get("/series", func(w http.ResponseWriter, _ *http.Request) {
		v, err := svc.GetSeriesBundle()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/series", func(w http.ResponseWriter, req *http.Request) {
		var body SeriesBundle
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		if err := svc.SaveSeriesBundle(body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.GetSeriesBundle()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})

	r.Get("/customers", func(w http.ResponseWriter, _ *http.Request) {
		list, err := svc.ListCustomers()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/customers", func(w http.ResponseWriter, req *http.Request) {
		var body Customer
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.UpsertCustomer(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/customers/{id}", func(w http.ResponseWriter, req *http.Request) {
		v, err := svc.GetCustomer(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/customers/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body Customer
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpsertCustomer(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/customers/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteCustomer(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})

	r.Get("/articles", func(w http.ResponseWriter, _ *http.Request) {
		list, err := svc.ListArticles()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/articles", func(w http.ResponseWriter, req *http.Request) {
		var body Article
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.UpsertArticle(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Put("/articles/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body Article
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpsertArticle(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/articles/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteArticle(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})

	r.Get("/units", func(w http.ResponseWriter, req *http.Request) {
		kind := req.URL.Query().Get("kind")
		if kind != "" {
			writeJSON(w, http.StatusOK, UnitChoicesForKind(kind))
			return
		}
		writeJSON(w, http.StatusOK, UnitChoices())
	})

	r.Get("/tasks", func(w http.ResponseWriter, req *http.Request) {
		list, err := svc.ListTasks(
			req.URL.Query().Get("project_id"),
			req.URL.Query().Get("customer_id"),
			req.URL.Query().Get("status"),
		)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/tasks", func(w http.ResponseWriter, req *http.Request) {
		var body Task
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.UpsertTask(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/tasks/{id}", func(w http.ResponseWriter, req *http.Request) {
		v, err := svc.GetTask(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/tasks/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body Task
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpsertTask(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/tasks/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteTask(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})
	r.Post("/tasks/{id}/start", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.StartTaskTimer(chi.URLParam(req, "id"), time.Now())
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/tasks/{id}/stop", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.StopTaskTimer(chi.URLParam(req, "id"), time.Now())
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/tasks/{id}/complete", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.CompleteTask(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})

	r.Get("/time-entries", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		list, err := svc.ListTimeEntries(TimeEntryFilter{
			TaskID:       q.Get("task_id"),
			ProjectID:    q.Get("project_id"),
			CustomerID:   q.Get("customer_id"),
			UnbilledOnly: q.Get("unbilled") == "1" || q.Get("unbilled") == "true",
			BillableOnly: q.Get("billable") == "1" || q.Get("billable") == "true",
		})
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/time-entries", func(w http.ResponseWriter, req *http.Request) {
		var body TimeEntry
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		if body.Billable == false && body.ID == "" {
			body.Billable = true
		}
		// Default new entries to billable when omitted: decode sets false.
		// Clients send billable explicitly; StartTaskTimer always billable.
		out, err := svc.UpsertTimeEntry(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Put("/time-entries/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body TimeEntry
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpsertTimeEntry(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/time-entries/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteTimeEntry(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})

	r.Get("/projects", func(w http.ResponseWriter, _ *http.Request) {
		list, err := svc.ListProjects()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/projects", func(w http.ResponseWriter, req *http.Request) {
		var body Project
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.UpsertProject(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/projects/{id}", func(w http.ResponseWriter, req *http.Request) {
		v, err := svc.GetProject(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/projects/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body Project
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpsertProject(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/projects/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteProject(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})

	r.Get("/invoices", func(w http.ResponseWriter, _ *http.Request) {
		list, err := svc.ListInvoices()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	r.Post("/invoices", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			CustomerID string `json:"customer_id"`
			ProjectID  string `json:"project_id"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.CreateInvoice(body.CustomerID, body.ProjectID)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/from-times", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			TimeEntryIDs []string `json:"time_entry_ids"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.CreateInvoiceFromTimes(body.TimeEntryIDs)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
		v, err := svc.GetInvoice(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	r.Put("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body Invoice
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		body.ID = chi.URLParam(req, "id")
		out, err := svc.UpdateInvoice(body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Delete("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
		if err := svc.DeleteInvoice(chi.URLParam(req, "id")); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
	})
	r.Post("/invoices/{id}/approve", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.Approve(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/preview", func(w http.ResponseWriter, req *http.Request) {
		var override *Invoice
		var body Invoice
		if err := json.NewDecoder(req.Body).Decode(&body); err == nil {
			if len(body.Lines) > 0 || body.CustomerID != "" || body.Subject != "" {
				override = &body
			}
		}
		pdf, err := svc.PreviewPDF(chi.URLParam(req, "id"), override)
		if err != nil {
			writeErr(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "inline; filename=\"preview.pdf\"")
		_, _ = w.Write(pdf)
	})
	r.Post("/invoices/{id}/replacement", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.CreateReplacement(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/credit-note", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.CreateCreditNote(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/status", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Status string `json:"status"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.SetStatus(chi.URLParam(req, "id"), body.Status)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/payment", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			PaidAmount string `json:"paid_amount"`
			PaidDate   string `json:"paid_date"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.RecordPayment(chi.URLParam(req, "id"), body.PaidAmount, body.PaidDate)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/dunning", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Stage string `json:"stage"`
		}
		_ = json.NewDecoder(req.Body).Decode(&body)
		out, err := svc.CreateDunning(chi.URLParam(req, "id"), body.Stage)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/invoices/{id}/dunning/{stage}/download", func(w http.ResponseWriter, req *http.Request) {
		path, err := svc.OpenDunningPDF(chi.URLParam(req, "id"), chi.URLParam(req, "stage"))
		if err != nil {
			writeErr(w, err)
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeErr(w, err)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(filepath.Base(path)))
		_, _ = io.Copy(w, f)
	})
	r.Post("/invoices/{id}/dunning/{stage}/reveal", func(w http.ResponseWriter, req *http.Request) {
		path, err := svc.RevealDunningPDF(chi.URLParam(req, "id"), chi.URLParam(req, "stage"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"path": path})
	})
	r.Get("/invoices/{id}/mail", func(w http.ResponseWriter, req *http.Request) {
		out, err := svc.ComposeInvoiceMail(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/invoices/{id}/send", func(w http.ResponseWriter, req *http.Request) {
		var body MailSend
		_ = json.NewDecoder(req.Body).Decode(&body)
		id := chi.URLParam(req, "id")
		if err := svc.SendEmail(id, body); err != nil {
			writeErr(w, err)
			return
		}
		out, err := svc.GetInvoice(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Get("/invoices/{id}/download/{kind}", func(w http.ResponseWriter, req *http.Request) {
		path, ct, err := svc.OpenArtifact(chi.URLParam(req, "id"), chi.URLParam(req, "kind"))
		if err != nil {
			writeErr(w, err)
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeErr(w, err)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(filepath.Base(path)))
		_, _ = io.Copy(w, f)
	})
	r.Post("/invoices/{id}/reveal-pdf", func(w http.ResponseWriter, req *http.Request) {
		path, err := svc.RevealInvoicePDF(chi.URLParam(req, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"path": path})
	})
}

func readUploadCSV(req *http.Request) ([]byte, error) {
	const maxUpload = 8 << 20 // 8 MiB
	if err := req.ParseMultipartForm(maxUpload); err != nil {
		// Also accept raw body / form field.
		if req.Body == nil {
			return nil, fmt.Errorf("%w: CSV file required", ErrValidation)
		}
		data, err := io.ReadAll(io.LimitReader(req.Body, maxUpload+1))
		if err != nil {
			return nil, err
		}
		if len(data) == 0 || len(data) > maxUpload {
			return nil, fmt.Errorf("%w: CSV file required (max 8 MiB)", ErrValidation)
		}
		return data, nil
	}
	f, _, err := req.FormFile("file")
	if err != nil {
		f, _, err = req.FormFile("csv")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: multipart field \"file\" required", ErrValidation)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUpload+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxUpload {
		return nil, fmt.Errorf("%w: empty or oversized CSV", ErrValidation)
	}
	return data, nil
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
	case errors.Is(err, ErrNotFound), strings.Contains(msg, "skald: not found"):
		status = http.StatusNotFound
	case errors.Is(err, ErrValidation), errors.Is(err, ErrBadStatus),
		errors.Is(err, ErrImmutable), errors.Is(err, ErrNotConfigured),
		strings.Contains(msg, "skald: validation"),
		strings.Contains(msg, "skald: invalid"),
		strings.Contains(msg, "skald: invoice is immutable"),
		strings.Contains(msg, "skald: not configured"):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": msg})
}
