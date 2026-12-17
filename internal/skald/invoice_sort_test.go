package skald

import (
	"testing"
	"time"
)

func TestInvoiceSortBefore(t *testing.T) {
	a := Invoice{Number: "R-00198", IssueDate: "2026-11-30"}
	b := Invoice{Number: "R-00190", IssueDate: "2026-04-30"}
	c := Invoice{Number: "", IssueDate: "2026-12-01", UpdatedAt: time.Now()}
	if !invoiceSortBefore(a, b) {
		t.Fatal("R-00198 should be above R-00190")
	}
	if !invoiceSortBefore(c, a) {
		t.Fatal("draft should be above numbered")
	}
	// Suffix variants must not jump above a higher base number.
	s := Invoice{Number: "R-00178-S", IssueDate: "2025-08-02"}
	if !invoiceSortBefore(a, s) {
		t.Fatal("R-00198 should be above R-00178-S")
	}
	if !invoiceSortBefore(s, Invoice{Number: "R-00178", IssueDate: "2025-08-02"}) {
		t.Fatal("R-00178-S should be above R-00178")
	}
	d := Invoice{Number: "R-00198", IssueDate: "2026-12-01"}
	e := Invoice{Number: "R-00198", IssueDate: "2026-11-01"}
	if !invoiceSortBefore(d, e) {
		t.Fatal("newer date first when same number")
	}
}
