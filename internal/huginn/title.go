package huginn

import (
	"fmt"
	"path/filepath"
	"strings"
)

// canonicalizeTitle builds a stable display title from doc_type + extracted
// fields so identical document layouts get consistent naming.
func canonicalizeTitle(docType, language, modelTitle string, extracted map[string]string) string {
	de := isGerman(language, modelTitle, extracted)
	switch docType {
	case "invoice":
		return invoiceTitle(de, extracted, modelTitle)
	case "receipt":
		return receiptTitle(de, extracted, modelTitle)
	case "contract":
		return labeledTitle(de, "Vertrag", "Contract", extracted["vendor"], extracted["customer"], modelTitle)
	case "letter":
		return firstNonEmpty(cleanTitle(modelTitle), pick(de, "Brief", "Letter"))
	case "email":
		return firstNonEmpty(cleanTitle(modelTitle), "E-Mail")
	case "id":
		return firstNonEmpty(cleanTitle(modelTitle), pick(de, "Ausweis", "ID document"))
	default:
		return firstNonEmpty(cleanTitle(modelTitle), pick(de, "Dokument", "Document"))
	}
}

// titleFromFilename turns "Stromnetzbetreiber_20230725.xlsx" into a readable fallback.
func titleFromFilename(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.Join(strings.Fields(name), " ")
	return strings.TrimSpace(name)
}

func isGenericTitle(title string) bool {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "", "dokument", "document", "other", "unbekannt", "unknown":
		return true
	default:
		return false
	}
}

func invoiceTitle(de bool, extracted map[string]string, fallback string) string {
	nr := strings.TrimSpace(extracted["invoice_number"])
	vendor := strings.TrimSpace(extracted["vendor"])
	customer := strings.TrimSpace(extracted["customer"])
	label := pick(de, "Rechnung", "Invoice")

	switch {
	case nr != "" && vendor != "" && customer != "":
		return fmt.Sprintf("%s %s – %s an %s", label, nr, vendor, customer)
	case nr != "" && vendor != "":
		return fmt.Sprintf("%s %s – %s", label, nr, vendor)
	case nr != "" && customer != "":
		return fmt.Sprintf("%s %s – %s", label, nr, customer)
	case nr != "":
		return fmt.Sprintf("%s %s", label, nr)
	case vendor != "" && customer != "":
		return fmt.Sprintf("%s – %s an %s", label, vendor, customer)
	case vendor != "":
		return fmt.Sprintf("%s – %s", label, vendor)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func receiptTitle(de bool, extracted map[string]string, fallback string) string {
	vendor := strings.TrimSpace(extracted["vendor"])
	amount := strings.TrimSpace(extracted["amount"])
	label := pick(de, "Beleg", "Receipt")
	switch {
	case vendor != "" && amount != "":
		return fmt.Sprintf("%s – %s (%s)", label, vendor, amount)
	case vendor != "":
		return fmt.Sprintf("%s – %s", label, vendor)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func labeledTitle(de bool, deLabel, enLabel, a, b, fallback string) string {
	label := pick(de, deLabel, enLabel)
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	switch {
	case a != "" && b != "":
		return fmt.Sprintf("%s – %s / %s", label, a, b)
	case a != "":
		return fmt.Sprintf("%s – %s", label, a)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func isGerman(language, title string, extracted map[string]string) bool {
	lang := strings.ToLower(strings.TrimSpace(language))
	if strings.HasPrefix(lang, "de") {
		return true
	}
	if strings.HasPrefix(lang, "en") {
		return false
	}
	blob := strings.ToLower(title + " " + extracted["vendor"] + " " + extracted["customer"])
	for _, w := range []string{"rechnung", "beleg", "vertrag", "gmbh", "ag ", "ug "} {
		if strings.Contains(blob, w) {
			return true
		}
	}
	return true // default German for this product
}

func pick(de bool, german, english string) string {
	if de {
		return german
	}
	return english
}

func cleanTitle(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
