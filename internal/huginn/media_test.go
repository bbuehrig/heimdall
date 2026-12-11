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

func TestLoadMediaUsesCachedPlainText(t *testing.T) {
	got, err := loadMedia("/no/such/file.xlsx", 3, "cached cell text Acme", "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "text" || got.Text != "cached cell text Acme" || got.Source != "xlsx" {
		t.Fatalf("unexpected %+v", got)
	}
}

func TestTruncateForClassify(t *testing.T) {
	short := "hello"
	got, trunc := truncateForClassify(short)
	if trunc || got != short {
		t.Fatalf("short text should pass through, got trunc=%v %q", trunc, got)
	}
	big := stringsRepeat("Netzbetreiber Zeile\n", 2000)
	got, trunc = truncateForClassify(big)
	if !trunc {
		t.Fatal("expected truncation")
	}
	if len(got) <= maxClassifyTextBytes {
		t.Fatalf("truncated marker should make result longer than cap prefix, len=%d", len(got))
	}
	if got[:maxClassifyTextBytes] != big[:maxClassifyTextBytes] {
		t.Fatal("prefix mismatch")
	}
}

func stringsRepeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
