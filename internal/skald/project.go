package skald

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// ComputeProjectBudget derives used/remaining quantity from linked invoices.
// Counts line quantities whose unit matches the project budget unit on
// approved/sent/paid invoices (draft & cancelled excluded). Credit notes
// with negative qty restore budget.
func ComputeProjectBudget(p Project, invoices []Invoice, articles []Article, customerName string) ProjectBudget {
	budgetUnit := NormalizeUnit(p.BudgetUnit)
	if budgetUnit == "" {
		budgetUnit = "HUR"
	}
	budget, _ := parseDec(p.BudgetQty)
	used := decimal.Zero
	billedNet := decimal.Zero
	billedGross := decimal.Zero
	invCount := 0
	for _, inv := range invoices {
		if inv.ProjectID != p.ID {
			continue
		}
		switch inv.Status {
		case StatusDraft, StatusCancelled:
			continue
		}
		invCount++
		if n, err := parseDec(inv.Totals.Net); err == nil {
			billedNet = billedNet.Add(n)
		}
		if g, err := parseDec(inv.Totals.Gross); err == nil {
			billedGross = billedGross.Add(g)
		}
		for _, line := range inv.Lines {
			if NormalizeUnit(line.Unit) != budgetUnit {
				continue
			}
			qty, err := parseDec(line.Quantity)
			if err != nil {
				continue
			}
			used = used.Add(qty)
		}
	}
	remaining := budget.Sub(used)
	pct := 0.0
	if budget.IsPositive() {
		pct, _ = used.Div(budget).Mul(decimal.NewFromInt(100)).Float64()
	}

	labels := make([]string, 0, len(p.ArticleIDs))
	for _, aid := range p.ArticleIDs {
		for _, a := range articles {
			if a.ID == aid {
				labels = append(labels, a.Description)
				break
			}
		}
	}

	return ProjectBudget{
		Project:       p,
		CustomerName:  customerName,
		UsedQty:       decStr(used),
		RemainingQty:  decStr(remaining),
		UsedPct:       pct,
		BudgetLabel:   unitDisplay(budgetUnit),
		InvoiceCount:  invCount,
		BilledNet:     decStr(billedNet),
		BilledGross:   decStr(billedGross),
		ArticleLabels: labels,
	}
}

func validateProject(p Project) error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("%w: project name required", ErrValidation)
	}
	if strings.TrimSpace(p.CustomerID) == "" {
		return fmt.Errorf("%w: customer_id required", ErrValidation)
	}
	if len(p.ArticleIDs) == 0 {
		return fmt.Errorf("%w: at least one article required", ErrValidation)
	}
	if strings.TrimSpace(p.BudgetQty) != "" {
		if _, err := parseDec(p.BudgetQty); err != nil {
			return fmt.Errorf("%w: budget_qty: %v", ErrValidation, err)
		}
	}
	return nil
}
