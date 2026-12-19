package skald

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// replacementRootNumber strips a storno suffix and a replacement suffix (-2, -3, …).
// Padded invoice counters such as R-2026-0001 stay intact.
func replacementRootNumber(number string) string {
	n := strings.TrimSpace(number)
	if len(n) >= 2 && strings.EqualFold(n[len(n)-2:], "-S") {
		n = n[:len(n)-2]
	}
	i := strings.LastIndex(n, "-")
	if i <= 0 {
		return n
	}
	suf := n[i+1:]
	v, err := strconv.Atoi(suf)
	if err != nil || v < 2 || suf != strconv.Itoa(v) {
		return n
	}
	return n[:i]
}

func (s *Service) nextReplacementNumber(originalNumber string) (string, error) {
	root := replacementRootNumber(originalNumber)
	if root == "" {
		return "", fmt.Errorf("%w: invoice has no number", ErrValidation)
	}
	for n := 2; n < 1000; n++ {
		candidate := fmt.Sprintf("%s-%d", root, n)
		if _, ok := s.findInvoiceByNumber(candidate); ok {
			continue
		}
		if _, ok := s.findInvoiceByNumber(candidate + "-S"); ok {
			continue
		}
		return candidate, nil
	}
	return "", fmt.Errorf("%w: no free replacement number for %s", ErrValidation, root)
}

func (s *Service) findReplacementFor(originalID string) (draft Invoice, active Invoice, hasDraft, hasActive bool, err error) {
	list, err := s.store.ListInvoices()
	if err != nil {
		return Invoice{}, Invoice{}, false, false, err
	}
	for _, inv := range list {
		if inv.Replaces != originalID {
			continue
		}
		switch inv.Status {
		case StatusDraft:
			if !hasDraft {
				draft, hasDraft = inv, true
			}
		case StatusCancelled:
			continue
		default:
			if !hasActive {
				active, hasActive = inv, true
			}
		}
	}
	return draft, active, hasDraft, hasActive, nil
}

// CreateReplacement opens or creates a draft that replaces a cancelled invoice.
// The replacement number ({root}-2, {root}-3, …) is assigned on approve.
// An existing open draft or still-active replacement is returned instead of a duplicate.
func (s *Service) CreateReplacement(originalID string) (Invoice, error) {
	orig, err := s.store.GetInvoice(originalID)
	if err != nil {
		return Invoice{}, err
	}
	if orig.Status != StatusCancelled {
		return Invoice{}, fmt.Errorf("%w: replacement only after storno", ErrValidation)
	}
	if isStornoNumber(orig.Number) || orig.CreditOf != "" {
		return Invoice{}, fmt.Errorf("%w: cannot replace a storno invoice", ErrValidation)
	}
	orig, err = s.replacementChainRoot(orig)
	if err != nil {
		return Invoice{}, err
	}
	if orig.Status != StatusCancelled {
		return Invoice{}, fmt.Errorf("%w: replacement only after storno", ErrValidation)
	}
	if isStornoNumber(orig.Number) || orig.CreditOf != "" {
		return Invoice{}, fmt.Errorf("%w: cannot replace a storno invoice", ErrValidation)
	}
	if strings.TrimSpace(orig.Number) == "" {
		return Invoice{}, fmt.Errorf("%w: invoice has no number", ErrValidation)
	}
	if len(orig.Lines) == 0 {
		return Invoice{}, fmt.Errorf("%w: original invoice has no lines", ErrValidation)
	}

	draft, active, hasDraft, hasActive, err := s.findReplacementFor(orig.ID)
	if err != nil {
		return Invoice{}, err
	}
	if hasDraft {
		return draft, nil
	}
	if hasActive {
		return active, nil
	}

	now := time.Now().UTC()
	today := now.Format("2006-01-02")
	lines := cloneInvoiceLines(orig.Lines)
	totals, err := ComputeTotals(lines)
	if err != nil {
		return Invoice{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	terms := orig.PaymentTermsDays
	if terms <= 0 {
		if cust, err := s.store.GetCustomer(orig.CustomerID); err == nil {
			terms = resolvePaymentTermsDays(0, cust.PaymentTermsDays)
		} else {
			terms = DefaultPaymentTermsDays
		}
	}

	inv := Invoice{
		ID:               uuid.NewString(),
		Status:           StatusDraft,
		CustomerID:       orig.CustomerID,
		ProjectID:        orig.ProjectID,
		Lines:            lines,
		TimeDetails:      append([]TimeDetail(nil), orig.TimeDetails...),
		Currency:         orig.Currency,
		IssueDate:        today,
		DeliveryDate:     today,
		PaymentTermsDays: terms,
		DueDate:          dueDateFromIssue(today, terms),
		PeriodStart:      orig.PeriodStart,
		PeriodEnd:        orig.PeriodEnd,
		Subject:          orig.Subject,
		Greeting:         orig.Greeting,
		BuyerReference:   orig.BuyerReference,
		Note:             fmt.Sprintf("Ersatz zu %s", orig.Number),
		Kind:             "Rechnung",
		Totals:           totals,
		Replaces:         orig.ID,
		SendEmail:        boolPtr(false),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if inv.Currency == "" {
		inv.Currency = "EUR"
	}
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	if err := s.lockTimeEntries(collectLineTimeIDs(inv.Lines), inv.ID); err != nil {
		_ = s.store.DeleteInvoice(inv.ID)
		_ = s.unlockTimeEntriesForInvoice(inv.ID)
		return Invoice{}, err
	}
	s.log.Info("skald replacement draft created", "original", orig.Number, "id", inv.ID, "replaces", orig.ID)
	return inv, nil
}

func (s *Service) replacementChainRoot(inv Invoice) (Invoice, error) {
	seen := map[string]struct{}{inv.ID: {}}
	cur := inv
	for {
		parentID := strings.TrimSpace(cur.Replaces)
		if parentID == "" {
			return cur, nil
		}
		if _, ok := seen[parentID]; ok {
			return Invoice{}, fmt.Errorf("%w: replacement chain cycle", ErrValidation)
		}
		parent, err := s.store.GetInvoice(parentID)
		if err != nil {
			return Invoice{}, err
		}
		seen[parent.ID] = struct{}{}
		cur = parent
	}
}

func cloneInvoiceLines(lines []Line) []Line {
	out := make([]Line, len(lines))
	for i, l := range lines {
		out[i] = l
		if len(l.TimeEntryIDs) > 0 {
			out[i].TimeEntryIDs = append([]string(nil), l.TimeEntryIDs...)
		}
	}
	return out
}
