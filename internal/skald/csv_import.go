package skald

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"unicode"

	"github.com/shopspring/decimal"
)

const extSourceCSV = "papierkram-csv"

// ImportResult summarizes an import run.
type ImportResult struct {
	Created int      `json:"created"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors,omitempty"`
}

// ImportCustomersCSV imports Papierkram Kontakte / „Einträge“ CSV (semicolon, UTF-8).
func (s *Service) ImportCustomersCSV(data []byte) (ImportResult, error) {
	rows, err := parseFlexibleCSV(data)
	if err != nil {
		return ImportResult{}, err
	}
	if len(rows) == 0 {
		return ImportResult{}, fmt.Errorf("%w: CSV has no data rows", ErrValidation)
	}
	var out ImportResult
	for i, row := range rows {
		name := cleanCSVText(csvGet(row, "name", "firma", "company", "kundenname", "bezeichnung"))
		if name == "" {
			out.Skipped++
			continue
		}
		role := strings.ToLower(csvGet(row, "kontaktart", "kontakttyp", "art", "rolle", "contact_type", "typ", "art des kontakts"))
		if strings.Contains(role, "liefer") || strings.Contains(role, "supplier") || strings.Contains(role, "vendor") {
			out.Skipped++
			continue
		}
		number := csvGet(row,
			"kunden-/lieferantennr.", "kunden-/lieferantennr",
			"kunden-nr", "kunden-nr.", "kundennummer", "customer_no", "nr",
		)
		contactEmail := csvGet(row, "e-mail (standardempfaenger)", "email (standardempfaenger)")
		email := csvGet(row, "e-mail", "email", "mail")
		if email == "" {
			email = contactEmail
		}
		street := csvGet(row, "strasse (post)", "straße (post)", "strasse", "straße", "street", "anschrift", "adresse")
		zip := csvGet(row, "plz (post)", "plz", "postal_code", "zip")
		city := csvGet(row, "stadt (post)", "stadt", "ort", "city")
		country := csvGet(row, "land (post)", "land", "country")
		physStreet := csvGet(row, "strasse (haus)", "straße (haus)")
		physZip := csvGet(row, "plz (haus)")
		physCity := csvGet(row, "stadt (haus)")
		if street == "" {
			street = physStreet
		}
		if zip == "" {
			zip = physZip
		}
		if city == "" {
			city = physCity
		}
		vat := csvGet(row, "ustid", "ust-idnr", "ust-idnr.", "ust_idnr", "ust-id", "vat_id")
		notes := csvGet(row, "notiz", "notizen", "notes", "bemerkung")
		phone := csvGet(row, "telefon", "phone", "tel")
		fax := csvGet(row, "fax")
		website := csvGet(row, "website", "web", "homepage")
		contactPhone := csvGet(row, "telefonnummer (standardempfaenger)", "telefon (standardempfaenger)")
		contactMobile := csvGet(row, "handynummer (standardempfaenger)", "handy (standardempfaenger)", "mobil (standardempfaenger)")
		if phone == "" {
			phone = firstNonEmpty(contactPhone, contactMobile)
		}

		if email == "" {
			email = fmt.Sprintf("import+csv%d@localhost", i+1)
		}
		if street == "" {
			street = "—"
		}
		if zip == "" {
			zip = "00000"
		}
		if city == "" {
			city = "Unbekannt"
		}

		// Include name in external id — Papierkram CSVs can reuse the same Kundennummer.
		ext := extSourceCSV + ":" + firstNonEmpty(number, "nonum") + ":" + normNameKey(name)

		cust := Customer{
			Name:               name,
			Number:             number,
			Street:             street,
			PostalCode:         zip,
			City:               city,
			CountryCode:        mapCountryCode(country),
			PhysicalStreet:     physStreet,
			PhysicalPostalCode: physZip,
			PhysicalCity:       physCity,
			VATID:              vat,
			Email:              email,
			Phone:              phone,
			Fax:                fax,
			Mobile:             contactMobile,
			Website:            website,
			BankName:           csvGet(row, "bankname", "bank"),
			BankAccount:        csvGet(row, "kontonummer", "konto", "account"),
			BankCode:           csvGet(row, "blz", "bankleitzahl"),
			IBAN:               csvGet(row, "iban"),
			BIC:                csvGet(row, "bic", "swift"),
			SEPAMandateRef:     csvGet(row, "sepa-mandatsreferenz", "sepa mandatsreferenz", "sepa_mandate"),
			SEPAAccepted:       csvGet(row, "sepa-lastschrift akzeptiert", "sepa lastschrift akzeptiert"),
			ContactSalutation:  csvGet(row, "anrede (standardempfaenger)", "anrede"),
			ContactTitle:       csvGet(row, "titel (standardempfaenger)", "titel"),
			ContactFirstName:   csvGet(row, "vorname (standardempfaenger)", "vorname"),
			ContactLastName:    csvGet(row, "nachname (standardempfaenger)", "nachname"),
			ContactEmail:       contactEmail,
			ContactPhone:       contactPhone,
			ContactFax:         csvGet(row, "fax (standardempfaenger)"),
			ContactMobile:      contactMobile,
			ContactSkype:       csvGet(row, "skype (standardempfaenger)", "skype"),
			ContactNotes:       csvGet(row, "notiz (standardempfaenger)"),
			Notes:              notes,
			ExternalID:         ext,
			ExternalSource:     extSourceCSV,
		}

		if existing, ok := s.findCustomerForImport(cust); ok {
			cust.ID = existing.ID
			cust.PaymentTermsDays = existing.PaymentTermsDays
			cust.BuyerReference = existing.BuyerReference
			cust.InvoiceEmail = existing.InvoiceEmail
			cust.InvoiceMailSubject = existing.InvoiceMailSubject
			cust.InvoiceMailBody = existing.InvoiceMailBody
			if _, err := s.UpsertCustomer(cust); err != nil {
				out.Errors = append(out.Errors, fmt.Sprintf("row %d %s: %v", i+2, name, err))
				out.Skipped++
				continue
			}
			out.Updated++
			continue
		}
		if _, err := s.UpsertCustomer(cust); err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("row %d %s: %v", i+2, name, err))
			out.Skipped++
			continue
		}
		out.Created++
	}
	return out, nil
}

// ImportArticlesCSV imports Papierkram „Waren und Dienstleistungen“ CSV
// (Name;Artikelnummer;Beschreibung;Typ;Netto-Preis;Einheit…;USt.-Satz).
func (s *Service) ImportArticlesCSV(data []byte) (ImportResult, error) {
	rows, err := parseFlexibleCSV(data)
	if err != nil {
		return ImportResult{}, err
	}
	if len(rows) == 0 {
		return ImportResult{}, fmt.Errorf("%w: CSV has no data rows", ErrValidation)
	}
	seller, _ := s.store.GetSeller()
	defaultTax := firstNonEmpty(seller.DefaultTaxRate, "19")

	var out ImportResult
	for i, row := range rows {
		name := cleanCSVText(csvGetExact(row, "name", "bezeichnung", "titel"))
		if name == "" {
			out.Skipped++
			continue
		}
		// Prefer exact Artikelnummer columns — avoid loose "nr" matches on other fields.
		sku := strings.TrimSpace(csvGetExact(row,
			"artikelnummer", "artikel-nr", "artikel-nr.", "artikel nr", "artikel-nummer",
			"sku", "item number", "item_number", "product code",
		))
		descExtra := strings.TrimSpace(csvGet(row, "beschreibung", "description", "notiz"))
		typ := strings.ToLower(csvGetExact(row, "typ", "type", "artikeltyp", "produkttyp"))
		priceRaw := csvGet(row,
			"netto-preis", "nettpreis", "netto preis", "nettopreis",
			"preis", "price", "stundensatz", "einzelpreis", "verkaufspreis", "betrag",
		)
		unitRaw := csvGet(row,
			"einheitbezeichnung einzel", "einheitbezeichnung", "einheit", "unit",
			"einheitbezeichnung mehrfach",
		)
		taxRaw := csvGet(row,
			"ust.-satz", "ust-satz", "ust. satz", "ust satz", "ustsatz",
			"mwst.-satz", "mwst-satz", "mwst satz", "steuersatz", "umsatzsteuer",
			"tax_rate", "tax rate", "vat",
		)

		price := "0.00"
		if strings.TrimSpace(priceRaw) != "" {
			if p, err := parseGermanDecimal(priceRaw); err == nil {
				price = decStr(p)
			} else {
				out.Errors = append(out.Errors, fmt.Sprintf("row %d %s: price %q: %v", i+2, name, priceRaw, err))
			}
		}
		tax := defaultTax
		if strings.TrimSpace(taxRaw) != "" {
			tax = parseCSVTaxPercent(taxRaw)
		}
		kind := classifyArticleKind(typ, unitRaw)
		unit := NormalizeUnit(unitRaw)
		if !isKnownUnit(unit) {
			low := strings.ToLower(unitRaw)
			switch {
			case strings.Contains(low, "stunde") || strings.Contains(low, "hour"):
				unit = "HUR"
			case strings.Contains(low, "tag") || strings.Contains(low, "day"):
				unit = "DAY"
			case unitRaw == "" || unitRaw == "1":
				if kind == ArticleKindService {
					unit = "HUR"
				} else {
					unit = "C62"
				}
			default:
				unit = "C62"
			}
		}
		description := name
		if descExtra != "" && !strings.EqualFold(descExtra, name) {
			// Keep catalog title as Name; long Papierkram text stays out of the short label.
			_ = descExtra
		}

		ext := extSourceCSV + ":article:" + firstNonEmpty(sku, normNameKey(name))
		art := Article{
			Kind:           kind,
			SKU:            sku,
			Description:    description,
			Unit:           unit,
			UnitPrice:      price,
			TaxRate:        tax,
			TaxCategory:    "S",
			ExternalID:     ext,
			ExternalSource: extSourceCSV,
		}
		if existing, found := s.findArticleByExternal(extSourceCSV, ext); found {
			art.ID = existing.ID
		} else if sku != "" {
			if existing, found := s.findArticleBySKU(sku); found {
				art.ID = existing.ID
			}
		}
		if art.ID == "" {
			if existing, found := s.findArticleByDescription(name); found {
				art.ID = existing.ID
				// Keep prior SKU only when CSV has none; prices/tax/kind always from CSV.
				if art.SKU == "" {
					art.SKU = existing.SKU
				}
			}
		}
		// Also match project stubs created as papierkram-csv:svc:<name>.
		if art.ID == "" {
			svcExt := extSourceCSV + ":svc:" + strings.ToLower(strings.TrimSpace(name))
			if existing, found := s.findArticleByExternal(extSourceCSV, svcExt); found {
				art.ID = existing.ID
				if art.SKU == "" {
					art.SKU = existing.SKU
				}
			}
		}
		if art.ID != "" {
			if _, err := s.UpsertArticle(art); err != nil {
				out.Errors = append(out.Errors, fmt.Sprintf("row %d %s: %v", i+2, name, err))
				out.Skipped++
				continue
			}
			out.Updated++
			continue
		}
		if _, err := s.UpsertArticle(art); err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("row %d %s: %v", i+2, name, err))
			out.Skipped++
			continue
		}
		out.Created++
	}
	return out, nil
}

// classifyArticleKind maps Papierkram Typ (+ Einheit) to product|service.
func classifyArticleKind(typ, unitRaw string) string {
	t := strings.ToLower(strings.TrimSpace(typ))
	u := strings.ToLower(strings.TrimSpace(unitRaw))
	switch {
	case strings.Contains(t, "dienst"), strings.Contains(t, "service"), strings.Contains(t, "leistung"):
		return ArticleKindService
	case strings.Contains(t, "ware"), strings.Contains(t, "produkt"), strings.Contains(t, "product"),
		strings.Contains(t, "artikel"), strings.Contains(t, "goods"):
		return ArticleKindProduct
	case strings.Contains(u, "stunde"), strings.Contains(u, "hour"), strings.Contains(u, "tag"), strings.Contains(u, "day"):
		return ArticleKindService
	case NormalizeUnit(unitRaw) != "" && isTimeBasedUnit(NormalizeUnit(unitRaw)):
		return ArticleKindService
	default:
		return ArticleKindProduct
	}
}

// csvGetExact prefers exact normalized header matches (no substring fallback).
func csvGetExact(row map[string]string, keys ...string) string {
	for _, k := range keys {
		nk := normalizeHeader(k)
		if v, ok := row[nk]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func parseCSVTaxPercent(s string) string {
	d, err := parseGermanDecimal(s)
	if err != nil {
		return "19"
	}
	if d.IsZero() {
		return "0"
	}
	// Papierkram often exports 0.19 instead of 19.
	if d.LessThanOrEqual(decimal.NewFromInt(1)) {
		d = d.Mul(decimal.NewFromInt(100))
	}
	return snapTaxRate(d)
}

func isKnownUnit(code string) bool {
	code = NormalizeUnit(code)
	for _, u := range UnitChoices() {
		if u.Code == code {
			return true
		}
	}
	return false
}

func priceIsZero(s string) bool {
	d, err := parseDec(s)
	return err != nil || !d.IsPositive()
}

func (s *Service) findCustomerForImport(c Customer) (Customer, bool) {
	if c.ExternalID != "" {
		if existing, ok := s.findCustomerByExternal(extSourceCSV, c.ExternalID); ok {
			return existing, true
		}
	}
	list, err := s.store.ListCustomers()
	if err != nil {
		return Customer{}, false
	}
	nameKey := normNameKey(c.Name)
	for _, x := range list {
		if normNameKey(x.Name) != nameKey {
			continue
		}
		// Same display name with different Kundennummer = distinct Papierkram contacts.
		if c.Number != "" && x.Number != "" && c.Number != x.Number {
			continue
		}
		return x, true
	}
	return Customer{}, false
}

func (s *Service) findCustomerByExternal(source, extID string) (Customer, bool) {
	list, err := s.store.ListCustomers()
	if err != nil {
		return Customer{}, false
	}
	for _, c := range list {
		if c.ExternalSource == source && c.ExternalID == extID {
			return c, true
		}
	}
	return Customer{}, false
}

func (s *Service) findArticleByExternal(source, extID string) (Article, bool) {
	list, err := s.store.ListArticles()
	if err != nil {
		return Article{}, false
	}
	for _, a := range list {
		if a.ExternalSource == source && a.ExternalID == extID {
			return a, true
		}
	}
	return Article{}, false
}

func (s *Service) findArticleBySKU(sku string) (Article, bool) {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return Article{}, false
	}
	list, err := s.store.ListArticles()
	if err != nil {
		return Article{}, false
	}
	key := strings.ToLower(sku)
	for _, a := range list {
		if strings.ToLower(strings.TrimSpace(a.SKU)) == key {
			return a, true
		}
	}
	return Article{}, false
}

func (s *Service) findArticleByDescription(desc string) (Article, bool) {
	key := normNameKey(desc)
	if key == "" {
		return Article{}, false
	}
	list, err := s.store.ListArticles()
	if err != nil {
		return Article{}, false
	}
	var fallback Article
	var hasFallback bool
	for _, a := range list {
		if normNameKey(a.Description) != key {
			continue
		}
		if !priceIsZero(a.UnitPrice) {
			return a, true
		}
		if !hasFallback {
			fallback = a
			hasFallback = true
		}
	}
	if hasFallback {
		return fallback, true
	}
	return Article{}, false
}

func parseFlexibleCSV(data []byte) ([]map[string]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	data = bytes.ReplaceAll(data, []byte("\r"), []byte("\n"))
	// Drop leading blank lines (Papierkram project export often starts with \n).
	for bytes.HasPrefix(data, []byte("\n")) {
		data = data[1:]
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%w: empty CSV", ErrValidation)
	}
	delim := detectDelimiter(data)
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = delim
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: CSV parse: %v", ErrValidation, err)
	}
	// Find first non-empty header row.
	start := 0
	for start < len(records) && rowEmpty(records[start]) {
		start++
	}
	if start >= len(records)-1 {
		return nil, fmt.Errorf("%w: CSV needs header + rows", ErrValidation)
	}
	headers := make([]string, len(records[start]))
	for i, h := range records[start] {
		headers[i] = normalizeHeader(h)
	}
	out := make([]map[string]string, 0, len(records)-start-1)
	for _, rec := range records[start+1:] {
		if rowEmpty(rec) {
			continue
		}
		m := map[string]string{}
		for i, h := range headers {
			if h == "" || i >= len(rec) {
				continue
			}
			m[h] = strings.TrimSpace(rec[i])
		}
		out = append(out, m)
	}
	return out, nil
}

func detectDelimiter(data []byte) rune {
	line := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		line = data[:i]
	}
	semi := bytes.Count(line, []byte{';'})
	comma := bytes.Count(line, []byte{','})
	tab := bytes.Count(line, []byte{'\t'})
	if tab >= semi && tab >= comma && tab > 0 {
		return '\t'
	}
	if semi >= comma {
		return ';'
	}
	return ','
}

func normalizeHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.ReplaceAll(h, "ä", "ae")
	h = strings.ReplaceAll(h, "ö", "oe")
	h = strings.ReplaceAll(h, "ü", "ue")
	h = strings.ReplaceAll(h, "ß", "ss")
	var b strings.Builder
	for _, r := range h {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' || r == '/' || r == '(' || r == ')' {
			b.WriteRune(r)
		} else if unicode.IsSpace(r) {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func csvGet(row map[string]string, keys ...string) string {
	for _, k := range keys {
		nk := normalizeHeader(k)
		if v, ok := row[nk]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	for _, k := range keys {
		nk := normalizeHeader(k)
		for hk, v := range row {
			if (hk == nk || strings.Contains(hk, nk) || strings.Contains(nk, hk)) && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

func rowEmpty(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func cleanCSVText(s string) string {
	s = strings.ReplaceAll(s, "\u00ad", "") // soft hyphen
	s = strings.ReplaceAll(s, "\u200b", "")
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

func normNameKey(s string) string {
	s = strings.ToLower(cleanCSVText(s))
	s = strings.ReplaceAll(s, "®", "")
	return strings.Join(strings.Fields(s), " ")
}

func mapCountryCode(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "", "deutschland", "germany", "de":
		return "DE"
	case "oesterreich", "österreich", "austria", "at":
		return "AT"
	case "schweiz", "switzerland", "ch":
		return "CH"
	default:
		if len(name) == 2 {
			return strings.ToUpper(name)
		}
		return "DE"
	}
}

func parseGermanDecimal(s string) (decimal.Decimal, error) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"`)
	if s == "" {
		return decimal.Zero, nil
	}
	// 1.266,00 → 1266.00
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	}
	return parseDec(s)
}

func snapTaxRate(pct decimal.Decimal) string {
	candidates := []string{"0", "7", "19", "5", "16"}
	best := "19"
	bestDiff := decimal.NewFromInt(1000)
	for _, c := range candidates {
		cd, _ := parseDec(c)
		diff := pct.Sub(cd).Abs()
		if diff.LessThan(bestDiff) {
			bestDiff = diff
			best = c
		}
	}
	if bestDiff.GreaterThan(decimal.NewFromFloat(0.6)) {
		return pct.Round(0).StringFixed(0)
	}
	return best
}

func normalizeCSVDate(s string) string {
	s = strings.TrimSpace(strings.Trim(s, `"`))
	if s == "" || s == "9999-01-01" || s == "9999-12-31" {
		return ""
	}
	if len(s) == 10 && s[2] == '.' && s[5] == '.' {
		return s[6:10] + "-" + s[3:5] + "-" + s[0:2]
	}
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		return s[:10]
	}
	return s
}
