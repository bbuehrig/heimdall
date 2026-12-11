package extract

import (
	"bytes"
	"encoding/xml"
	"strings"
)

// collectOOXMLText keeps character data from w:t / a:t style runs (local name "t").
func collectOOXMLText(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var b strings.Builder
	inT := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				inT = true
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				inT = false
			}
			if t.Name.Local == "p" || t.Name.Local == "br" {
				b.WriteByte('\n')
			}
		case xml.CharData:
			if inT {
				b.Write(t)
			}
		}
	}
	return b.String()
}

// collectODFText keeps character data from OpenDocument content.xml / flat ODF.
func collectODFText(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "line-break":
				b.WriteByte('\n')
			case "tab":
				b.WriteByte('\t')
			case "s":
				b.WriteByte(' ')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "p", "h", "table-row", "list-item":
				b.WriteByte('\n')
			}
		case xml.CharData:
			b.Write(t)
		}
	}
	return b.String()
}
