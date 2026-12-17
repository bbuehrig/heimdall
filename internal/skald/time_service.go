package skald

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// --- Tasks ---

func (s *Service) ListTasks(projectID, customerID, status string) ([]Task, error) {
	all, err := s.store.ListTasks()
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(all))
	for _, t := range all {
		if projectID != "" && t.ProjectID != projectID {
			continue
		}
		if customerID != "" && t.CustomerID != customerID {
			continue
		}
		if status != "" && t.Status != status {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *Service) GetTask(id string) (Task, error) { return s.store.GetTask(id) }

func (s *Service) UpsertTask(t Task) (Task, error) {
	now := time.Now().UTC()
	if t.ID == "" {
		t.ID = uuid.NewString()
		t.CreatedAt = now
	} else if existing, err := s.store.GetTask(t.ID); err == nil {
		t.CreatedAt = existing.CreatedAt
		if t.Status == "" {
			t.Status = existing.Status
		}
		// Preserve live timer segments when the client omits them.
		if t.Segments == nil {
			t.Segments = existing.Segments
		}
	} else {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if strings.TrimSpace(t.Title) == "" {
		return t, fmt.Errorf("%w: title required", ErrValidation)
	}
	if t.ProjectID == "" {
		return t, fmt.Errorf("%w: project_id required", ErrValidation)
	}
	proj, err := s.store.GetProject(t.ProjectID)
	if err != nil {
		return t, err
	}
	t.CustomerID = proj.CustomerID
	if t.ServiceArticleID == "" {
		return t, fmt.Errorf("%w: service_article_id required", ErrValidation)
	}
	art, err := s.store.GetArticle(t.ServiceArticleID)
	if err != nil {
		return t, err
	}
	if !IsServiceArticle(art) {
		return t, fmt.Errorf("%w: article must be a service", ErrValidation)
	}
	if t.Status == "" {
		t.Status = TaskStatusOpen
	}
	if t.Status != TaskStatusOpen && t.Status != TaskStatusDone {
		return t, fmt.Errorf("%w: invalid task status", ErrValidation)
	}
	if err := s.store.SaveTask(t); err != nil {
		return t, err
	}
	return t, nil
}

func (s *Service) DeleteTask(id string) error {
	entries, err := s.store.ListTimeEntries()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.TaskID != id {
			continue
		}
		if e.InvoiceID != "" {
			return fmt.Errorf("%w: task has invoiced time entries", ErrValidation)
		}
		if err := s.store.DeleteTimeEntry(e.ID); err != nil {
			return err
		}
	}
	return s.store.DeleteTask(id)
}

// CompleteTask stops any running segment, applies 15-min rounding, creates one
// TimeEntry, clears segments, and marks the task done.
func (s *Service) CompleteTask(id string) (CompleteTaskResult, error) {
	var empty CompleteTaskResult
	t, err := s.store.GetTask(id)
	if err != nil {
		return empty, err
	}
	if t.Status != TaskStatusOpen {
		return empty, fmt.Errorf("%w: task is not open", ErrValidation)
	}
	if _, err := s.StopTaskTimer(id, time.Now()); err != nil {
		if !errors.Is(err, ErrNotFound) {
			return empty, err
		}
	}
	t, err = s.store.GetTask(id)
	if err != nil {
		return empty, err
	}
	now := time.Now().UTC()
	entry, err := BuildRoundedEntryFromSegments(t, now)
	if err != nil {
		return empty, fmt.Errorf("%w: no tracked time to finalize — use Start/Stop first", ErrValidation)
	}
	entry.ID = uuid.NewString()
	if err := s.store.SaveTimeEntry(entry); err != nil {
		return empty, err
	}
	t.Status = TaskStatusDone
	t.Segments = nil
	t.UpdatedAt = now
	if err := s.store.SaveTask(t); err != nil {
		return empty, err
	}
	return CompleteTaskResult{Task: t, TimeEntry: entry}, nil
}

// --- Time entries ---

func (s *Service) ListTimeEntries(filter TimeEntryFilter) ([]TimeEntry, error) {
	all, err := s.store.ListTimeEntries()
	if err != nil {
		return nil, err
	}
	out := make([]TimeEntry, 0, len(all))
	for _, e := range all {
		if filter.TaskID != "" && e.TaskID != filter.TaskID {
			continue
		}
		if filter.ProjectID != "" && e.ProjectID != filter.ProjectID {
			continue
		}
		if filter.CustomerID != "" && e.CustomerID != filter.CustomerID {
			continue
		}
		if filter.UnbilledOnly && e.InvoiceID != "" {
			continue
		}
		if filter.BillableOnly && !e.Billable {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// TimeEntryFilter selects time entries for list / invoice.
type TimeEntryFilter struct {
	TaskID       string
	ProjectID    string
	CustomerID   string
	UnbilledOnly bool
	BillableOnly bool
}

func (s *Service) GetTimeEntry(id string) (TimeEntry, error) {
	return s.store.GetTimeEntry(id)
}

func (s *Service) UpsertTimeEntry(e TimeEntry) (TimeEntry, error) {
	now := time.Now().UTC()
	var existing TimeEntry
	if e.ID != "" {
		var err error
		existing, err = s.store.GetTimeEntry(e.ID)
		if err == nil {
			if existing.InvoiceID != "" {
				return e, fmt.Errorf("%w: time entry is locked by invoice", ErrImmutable)
			}
			e.CreatedAt = existing.CreatedAt
			e.InvoiceID = existing.InvoiceID
			if e.ExternalID == "" {
				e.ExternalID = existing.ExternalID
				e.ExternalSource = existing.ExternalSource
			}
		} else if err != ErrNotFound {
			return e, err
		}
	}
	if e.ID == "" {
		e.ID = uuid.NewString()
		e.CreatedAt = now
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now
	}
	e.UpdatedAt = now
	task, err := s.store.GetTask(e.TaskID)
	if err != nil {
		return e, err
	}
	e.ProjectID = task.ProjectID
	e.CustomerID = task.CustomerID
	if e.ServiceArticleID == "" {
		e.ServiceArticleID = firstNonEmpty(existing.ServiceArticleID, task.ServiceArticleID)
	}
	if e.Title == "" {
		e.Title = firstNonEmpty(existing.Title, task.Title)
	}
	art, err := s.store.GetArticle(e.ServiceArticleID)
	if err != nil {
		return e, fmt.Errorf("%w: service_article_id required", ErrValidation)
	}
	if !IsServiceArticle(art) {
		return e, fmt.Errorf("%w: article must be a service", ErrValidation)
	}
	if e.StartedAt.IsZero() {
		return e, fmt.Errorf("%w: started_at required", ErrValidation)
	}
	ApplyTimeRounding(&e)
	if err := s.store.SaveTimeEntry(e); err != nil {
		return e, err
	}
	return e, nil
}

func (s *Service) DeleteTimeEntry(id string) error {
	e, err := s.store.GetTimeEntry(id)
	if err != nil {
		return err
	}
	if e.InvoiceID != "" {
		return fmt.Errorf("%w: time entry is locked by invoice", ErrImmutable)
	}
	return s.store.DeleteTimeEntry(id)
}

// StartTaskTimer records an exact start on the task (no rounding, no TimeEntry yet).
func (s *Service) StartTaskTimer(taskID string, at time.Time) (Task, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return Task{}, err
	}
	if task.Status != TaskStatusOpen {
		return Task{}, fmt.Errorf("%w: task is not open", ErrValidation)
	}
	if TaskHasRunning(task) {
		return Task{}, fmt.Errorf("%w: task already has a running timer", ErrValidation)
	}
	if at.IsZero() {
		at = time.Now()
	}
	task.Segments = append(task.Segments, TaskSegment{StartedAt: at})
	task.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveTask(task); err != nil {
		return Task{}, err
	}
	return task, nil
}

// StopTaskTimer records an exact stop on the running segment (no rounding yet).
func (s *Service) StopTaskTimer(taskID string, at time.Time) (Task, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return Task{}, err
	}
	if at.IsZero() {
		at = time.Now()
	}
	found := false
	for i := range task.Segments {
		if task.Segments[i].StoppedAt == nil {
			stop := at
			if !stop.After(task.Segments[i].StartedAt) {
				stop = task.Segments[i].StartedAt.Add(time.Minute)
			}
			task.Segments[i].StoppedAt = &stop
			found = true
			break
		}
	}
	if !found {
		return Task{}, fmt.Errorf("%w: no running timer", ErrNotFound)
	}
	task.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveTask(task); err != nil {
		return Task{}, err
	}
	return task, nil
}

// LoadTimeDetailsFromEntries builds TimeDetail snapshots from stored time entries.
func (s *Service) LoadTimeDetailsFromEntries(entryIDs []string) ([]TimeDetail, error) {
	out := make([]TimeDetail, 0, len(entryIDs))
	for _, id := range entryIDs {
		if id == "" {
			continue
		}
		e, err := s.store.GetTimeEntry(id)
		if err != nil {
			continue
		}
		if e.StoppedAt == nil {
			continue
		}
		title := e.Title
		serviceID := e.ServiceArticleID
		if title == "" || serviceID == "" {
			if task, err := s.store.GetTask(e.TaskID); err == nil {
				if title == "" {
					title = task.Title
				}
				if serviceID == "" {
					serviceID = task.ServiceArticleID
				}
			}
		}
		serviceName := ""
		if serviceID != "" {
			if art, err := s.store.GetArticle(serviceID); err == nil {
				serviceName = art.Description
			}
		}
		out = append(out, TimeDetail{
			TimeEntryID:      e.ID,
			ServiceArticleID: serviceID,
			ServiceName:      serviceName,
			StartedAt:        e.StartedAt,
			StoppedAt:        *e.StoppedAt,
			Title:            title,
			Notes:            e.Notes,
			Minutes:          e.Minutes,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].StartedAt.Before(out[j].StartedAt)
	})
	return out, nil
}

func (s *Service) ensureInvoiceTimeDetails(inv *Invoice) {
	if inv == nil || len(inv.TimeDetails) > 0 {
		return
	}
	ids := make([]string, 0)
	for _, l := range inv.Lines {
		ids = append(ids, l.TimeEntryIDs...)
	}
	if len(ids) == 0 {
		return
	}
	if details, err := s.LoadTimeDetailsFromEntries(ids); err == nil && len(details) > 0 {
		inv.TimeDetails = details
	}
}

func collectLineTimeIDs(lines []Line) map[string]struct{} {
	m := make(map[string]struct{})
	for _, l := range lines {
		for _, id := range l.TimeEntryIDs {
			if id != "" {
				m[id] = struct{}{}
			}
		}
	}
	return m
}

func (s *Service) lockTimeEntries(ids map[string]struct{}, invoiceID string) error {
	for id := range ids {
		e, err := s.store.GetTimeEntry(id)
		if err != nil {
			return err
		}
		if e.InvoiceID != "" && e.InvoiceID != invoiceID {
			return fmt.Errorf("%w: time entry %s already invoiced", ErrValidation, id)
		}
		if e.StoppedAt == nil {
			return fmt.Errorf("%w: time entry %s still running", ErrValidation, id)
		}
		e.InvoiceID = invoiceID
		e.UpdatedAt = time.Now().UTC()
		if err := s.store.SaveTimeEntry(e); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) unlockTimeEntriesForInvoice(invoiceID string) error {
	entries, err := s.store.ListTimeEntries()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, e := range entries {
		if e.InvoiceID != invoiceID {
			continue
		}
		e.InvoiceID = ""
		e.UpdatedAt = now
		if err := s.store.SaveTimeEntry(e); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) syncTimeLocks(oldLines, newLines []Line, invoiceID string) error {
	oldIDs := collectLineTimeIDs(oldLines)
	newIDs := collectLineTimeIDs(newLines)
	for id := range oldIDs {
		if _, ok := newIDs[id]; ok {
			continue
		}
		e, err := s.store.GetTimeEntry(id)
		if err != nil {
			continue
		}
		if e.InvoiceID == invoiceID {
			e.InvoiceID = ""
			e.UpdatedAt = time.Now().UTC()
			_ = s.store.SaveTimeEntry(e)
		}
	}
	return s.lockTimeEntries(newIDs, invoiceID)
}

// invoiceLineDescription uses the task title on the invoice line (service name only as fallback).
func invoiceLineDescription(title, serviceName string) string {
	title = strings.TrimSpace(title)
	if title != "" {
		return title
	}
	return strings.TrimSpace(serviceName)
}

// CreateInvoiceFromTimes builds a draft invoice from unbilled time entries.
// Positions are grouped by service article + task title; individual entries are
// snapshotted into TimeDetails for the PDF "Abgerechnete Zeiten" page.
func (s *Service) CreateInvoiceFromTimes(entryIDs []string) (Invoice, error) {
	if len(entryIDs) == 0 {
		return Invoice{}, fmt.Errorf("%w: no time entries selected", ErrValidation)
	}
	type group struct {
		article Article
		title   string
		entries []TimeEntry
		mins    int
	}
	groups := map[string]*group{}
	var order []string
	var details []TimeDetail
	var customerID, projectID string
	for _, id := range entryIDs {
		e, err := s.store.GetTimeEntry(id)
		if err != nil {
			return Invoice{}, err
		}
		if e.InvoiceID != "" {
			return Invoice{}, fmt.Errorf("%w: time entry already invoiced", ErrValidation)
		}
		if e.StoppedAt == nil || e.Minutes <= 0 {
			return Invoice{}, fmt.Errorf("%w: time entry not complete", ErrValidation)
		}
		if !e.Billable {
			continue
		}
		serviceID := e.ServiceArticleID
		title := strings.TrimSpace(e.Title)
		if serviceID == "" || title == "" {
			task, err := s.store.GetTask(e.TaskID)
			if err != nil {
				return Invoice{}, err
			}
			if serviceID == "" {
				serviceID = task.ServiceArticleID
			}
			if title == "" {
				title = strings.TrimSpace(task.Title)
			}
		}
		if serviceID == "" {
			return Invoice{}, fmt.Errorf("%w: time entry missing service article", ErrValidation)
		}
		art, err := s.store.GetArticle(serviceID)
		if err != nil {
			return Invoice{}, err
		}
		if customerID == "" {
			customerID = e.CustomerID
			projectID = e.ProjectID
		} else if e.CustomerID != customerID {
			return Invoice{}, fmt.Errorf("%w: time entries must share one customer", ErrValidation)
		}
		groupKey := serviceID + "\x00" + strings.ToLower(title)
		g, ok := groups[groupKey]
		if !ok {
			g = &group{article: art, title: title}
			groups[groupKey] = g
			order = append(order, groupKey)
		}
		g.entries = append(g.entries, e)
		g.mins += e.Minutes
		details = append(details, TimeDetail{
			TimeEntryID:      e.ID,
			ServiceArticleID: serviceID,
			ServiceName:      art.Description,
			StartedAt:        e.StartedAt,
			StoppedAt:        *e.StoppedAt,
			Title:            title,
			Notes:            e.Notes,
			Minutes:          e.Minutes,
		})
	}
	if len(groups) == 0 {
		return Invoice{}, fmt.Errorf("%w: no billable time entries", ErrValidation)
	}

	sort.Slice(details, func(i, j int) bool {
		if details[i].StartedAt.Equal(details[j].StartedAt) {
			return details[i].Title < details[j].Title
		}
		return details[i].StartedAt.Before(details[j].StartedAt)
	})

	inv, err := s.CreateInvoice(customerID, projectID)
	if err != nil {
		return Invoice{}, err
	}
	// Replace project-prefill lines with task-title + service lines.
	inv.Lines = nil
	inv.TimeDetails = details
	var allIDs []string
	var periodStart, periodEnd time.Time
	for _, groupKey := range order {
		g := groups[groupKey]
		ids := make([]string, 0, len(g.entries))
		for _, e := range g.entries {
			ids = append(ids, e.ID)
			allIDs = append(allIDs, e.ID)
			if periodStart.IsZero() || e.StartedAt.Before(periodStart) {
				periodStart = e.StartedAt
			}
			if e.StoppedAt != nil && (periodEnd.IsZero() || e.StoppedAt.After(periodEnd)) {
				periodEnd = *e.StoppedAt
			}
		}
		qty := decimal.NewFromInt(int64(g.mins)).Div(decimal.NewFromInt(60)).StringFixed(2)
		inv.Lines = append(inv.Lines, Line{
			ArticleID:    g.article.ID,
			Description:  invoiceLineDescription(g.title, g.article.Description),
			Quantity:     qty,
			Unit:         NormalizeUnit(firstNonEmpty(g.article.Unit, "HUR")),
			UnitPrice:    g.article.UnitPrice,
			TaxRate:      g.article.TaxRate,
			TaxCategory:  firstNonEmpty(g.article.TaxCategory, "S"),
			TimeEntryIDs: ids,
		})
	}
	if !periodStart.IsZero() {
		inv.PeriodStart = periodStart.Format("2006-01-02")
	}
	if !periodEnd.IsZero() {
		inv.PeriodEnd = periodEnd.Format("2006-01-02")
	}
	totals, err := ComputeTotals(inv.Lines)
	if err != nil {
		return Invoice{}, err
	}
	inv.Totals = totals
	inv.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	idSet := map[string]struct{}{}
	for _, id := range allIDs {
		idSet[id] = struct{}{}
	}
	if err := s.lockTimeEntries(idSet, inv.ID); err != nil {
		return Invoice{}, err
	}
	return inv, nil
}
