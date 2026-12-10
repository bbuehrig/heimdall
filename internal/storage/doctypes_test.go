package storage

import "testing"

func TestSupportedOfficeTypes(t *testing.T) {
	cases := []string{
		"a.odt", "b.ods", "c.odp", "d.odg",
		"e.pages", "f.numbers", "g.key",
		"h.ppt", "i.pptx", "j.ppsx",
		"k.docx", "l.xlsx", "m.fodt",
	}
	for _, c := range cases {
		if !IsSupportedDocument(c) {
			t.Fatalf("expected supported: %s", c)
		}
		if ContentTypeForPath(c) == "application/octet-stream" {
			t.Fatalf("missing mime for %s", c)
		}
		if !IsOfficeBinary(c) {
			t.Fatalf("expected office binary: %s", c)
		}
	}
}
