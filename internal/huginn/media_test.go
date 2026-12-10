package huginn

import "testing"

func TestUsablePDFText(t *testing.T) {
	if usablePDFText("abc") {
		t.Fatal("short text should be unusable")
	}
	long := stringsRepeat("Rechnung Betrag Euro Datum Lieferant ", 5)
	if !usablePDFText(long) {
		t.Fatal("letter-rich text should be usable")
	}
}

func stringsRepeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
