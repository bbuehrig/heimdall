package huginn

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"heimdall/internal/storage"
)

var (
	reIBAN            = regexp.MustCompile(`(?i)\b([A-Z]{2}\d{2}(?:[ ]?[A-Z0-9]){11,30})\b`)
	reInvoiceDE       = regexp.MustCompile(`(?i)(?:rechnungs?\s*(?:nr\.?|nummer|no\.?|n[rr]?\.?)|invoice\s*(?:no\.?|number|#)|faktura\s*(?:nr\.?|nummer)?|facture\s*n[°o]?\.?|belegnummer)\s*[:.\s#]*([A-Z0-9][-A-Z0-9/.]{2,24})`)
	reInvoiceTilde    = regexp.MustCompile(`(?i)rechnung[~#:\s-]+([A-Z0-9][-A-Z0-9/.]{3,24})`)
	reInvoiceSubject  = regexp.MustCompile(`(?i)(?:rechnung|invoice|beleg)\s*(?:nr\.?|nummer|no\.?)?\s*([A-Z0-9][-A-Z0-9/.]{2,24})`)
	reCompanyVendor   = regexp.MustCompile(`(?i)\b((?:[A-ZÄÖÜ0-9][\wÄÖÜäöüß.&+'’/-]*\s+){0,6}(?:GmbH\s*&\s*Co\.?\s*KG|GmbH|AG|KG|UG(?:\s*\(haftungsbeschränkt\))?|Ltd\.?|LLC|Inc\.?|B\.V\.|e\.?\s*K\.?))\b`)
	reEMLHeader       = regexp.MustCompile(`(?im)^(From|To|Date|Subject):\s*(.+)$`)
	reGermanMonthDate = regexp.MustCompile(`(?i)\b([0-3]?\d)\.?\s+(Januar|Februar|März|Maerz|April|Mai|Juni|Juli|August|September|Oktober|November|Dezember)\s+((?:19|20)\d{2})\b`)
	reAmount          = regexp.MustCompile(`(?i)(?:gesamt(?:betrag)?|summe|brutto|total|amount|betrag|zu\s*zahlen|endl?\s*sum|montant)\s*[:.]?\s*(?:EUR|€|CHF|USD|\$)?\s*([0-9]{1,3}(?:[.\s,][0-9]{3})*(?:[.,][0-9]{2})|[0-9]+[.,][0-9]{2})`)
	reAmountLoose     = regexp.MustCompile(`(?i)(?:€|EUR|CHF|USD|\$)\s*([0-9]{1,3}(?:[.\s,][0-9]{3})*(?:[.,][0-9]{2})|[0-9]+[.,][0-9]{2})`)
	reAmountTrailing  = regexp.MustCompile(`(?i)([0-9]{1,3}(?:[.\s,][0-9]{3})*(?:[.,][0-9]{2})|[0-9]+[.,][0-9]{2})\s*(?:€|EUR|CHF|USD|\$)`)
	reDateDE          = regexp.MustCompile(`\b([0-3]?\d)[./-]([0-1]?\d)[./-]((?:19|20)\d{2})\b`)
	reDateISO         = regexp.MustCompile(`\b((?:19|20)\d{2})-([0-1]\d)-([0-3]\d)\b`)
	reCurrency        = regexp.MustCompile(`(?i)\b(EUR|CHF|USD|GBP|TRY|RON|SEK|UAH|PLN)\b|€|\$`)
	reMetaLine        = regexp.MustCompile(`(?im)^\s*([A-Za-zÄÖÜäöüß_ ]{2,24})\s*:\s*(.+?)\s*$`)
	reSerial          = regexp.MustCompile(`(?i)\b(?:seriennummer|serial(?:\s*no\.?)?|snr\.?)\s*:\s*([A-Z0-9][-A-Z0-9/.]{2,32})`)
	reVendorRef       = regexp.MustCompile(`(?i)\b(?:vendorref|vendor(?:\s*ref)?|lieferant)\s*:\s*(.+)`)
)

// enrichAnalysis fills missing extracted fields and may promote doc_type / confidence
// using deterministic heuristics over the authoritative document text.
func enrichAnalysis(res *storage.AnalysisResult, text, path string) {
	if res == nil {
		return
	}
	if res.Extracted == nil {
		res.Extracted = map[string]string{}
	}
	blob := text
	if strings.TrimSpace(blob) == "" {
		blob = res.FullText
	}
	blob = strings.TrimSpace(blob)

	base := filepath.Base(path)
	meta := parseStructuredMeta(blob)
	explicit := mapTypLabel(meta["typ"])
	if explicit == "" {
		explicit = mapTypLabel(meta["type"])
	}
	if explicit == "" {
		explicit = mapTypLabel(meta["doc_type"])
	}
	fileHint := filenameTypeHint(path)
	hint := ""
	if blob != "" {
		hint = heuristicDocType(blob, base)
	}

	// Explicit Typ: / filename labels beat a conflicting model guess (e.g. angebot → invoice).
	// Filename hints must run even when OCR/plain text is missing, and always win over the model.
	if explicit != "" {
		res.DocType = explicit
	} else if fileHint != "" {
		res.DocType = fileHint
	} else if hint != "" && (res.DocType == "" || res.DocType == "other") {
		res.DocType = hint
	} else if hint != "" && res.DocType != hint && res.Confidence < 0.55 {
		if keywordHits(strings.ToLower(blob), hint) >= 2 {
			res.DocType = hint
		}
	}

	// Normalize renamed aliases from older analyses / models.
	if res.DocType == "bank_statement" {
		res.DocType = "bank"
	}

	// Drop weak/stale promotions (e.g. IBAN-only → bank) when evidence is gone.
	res.DocType = constrainDocType(res.DocType, explicit, fileHint, hint, path, blob)

	agree := (explicit != "" && res.DocType == explicit) ||
		(fileHint != "" && res.DocType == fileHint) ||
		(hint != "" && res.DocType == hint)
	if blob == "" {
		res.Confidence = calibrateConfidence(res.Confidence, res.DocType, countFilled(res.Extracted), agree)
		res.Title = canonicalizeTitle(res.DocType, res.Language, res.Title, res.Extracted)
		refinePresentation(res, blob, path)
		if title := emlPreferredTitle(res, blob, path); title != "" {
			res.Title = title
		}
		return
	}

	setIfEmpty := func(key, val string) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		if strings.TrimSpace(res.Extracted[key]) == "" {
			res.Extracted[key] = val
		}
	}
	// Prefer structured / higher-quality values over weak model guesses.
	setPrefer := func(key, val string, better func(old, neu string) bool) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		old := strings.TrimSpace(res.Extracted[key])
		if old == "" || (better != nil && better(old, val)) {
			res.Extracted[key] = val
		}
	}

	setIfEmpty("iban", normalizeIBAN(firstMatch(reIBAN, blob, 1)))
	if v := strings.TrimSpace(meta["vendorref"]); v != "" {
		setPrefer("vendor", v, weakVendor)
	} else if v := firstMatch(reVendorRef, blob, 1); v != "" {
		setPrefer("vendor", cleanMetaValue(v), weakVendor)
	}
	if sn := strings.TrimSpace(meta["seriennummer"]); sn != "" {
		setPrefer("invoice_number", sn, weakInvoiceNumber)
	} else if sn := firstMatch(reSerial, blob, 1); sn != "" {
		setPrefer("invoice_number", sn, weakInvoiceNumber)
	}
	setIfEmpty("invoice_number", invoiceNumberFromText(blob))
	if res.DocType == "receipt" {
		if nr := receiptNumberFromText(blob); nr != "" {
			res.Extracted["invoice_number"] = nr
		}
	}
	setPrefer("vendor", vendorFromLetterhead(blob), weakVendor)

	if amt := firstMatch(reAmount, blob, 1); amt != "" {
		setPrefer("amount", normalizeAmount(amt), weakAmount)
	} else if amt := firstMatch(reAmountTrailing, blob, 1); amt != "" {
		setPrefer("amount", normalizeAmount(amt), weakAmount)
	} else if amt := firstMatch(reAmountLoose, blob, 1); amt != "" {
		setPrefer("amount", normalizeAmount(amt), weakAmount)
	}
	setIfEmpty("date", firstDate(blob))
	applyEMLHeaders(res, blob, path)
	if d := strings.TrimSpace(meta["datum"]); d != "" {
		if n := normalizeDateValue(d); n != "" {
			setIfEmpty("date", n)
		}
	}
	setIfEmpty("currency", firstCurrency(blob))

	normalizeExtracted(res.Extracted)
	if looksGermanDocument(blob, path) {
		res.Language = "de"
	}

	filled := countFilled(res.Extracted)
	res.Confidence = calibrateConfidence(res.Confidence, res.DocType, filled, agree)

	res.Title = canonicalizeTitle(res.DocType, res.Language, res.Title, res.Extracted)
	refinePresentation(res, blob, path)
	if title := emlPreferredTitle(res, blob, path); title != "" {
		res.Title = title
	}
}

func needsClassifyRetry(res *storage.AnalysisResult) bool {
	if res == nil {
		return true
	}
	if res.Error != "" {
		return true
	}
	if res.Confidence > 0 && res.Confidence < 0.45 {
		return true
	}
	if res.DocType == "" {
		return true
	}
	// "other" is often correct (offers, notes, protocols) — only retry when unsure.
	if res.DocType == "other" && res.Confidence < 0.55 {
		return true
	}
	if (res.DocType == "invoice" || res.DocType == "receipt") &&
		strings.TrimSpace(res.Extracted["vendor"]) == "" &&
		strings.TrimSpace(res.Extracted["amount"]) == "" &&
		strings.TrimSpace(res.Extracted["invoice_number"]) == "" {
		return true
	}
	return false
}

func preferAnalysis(a, b *storage.AnalysisResult) *storage.AnalysisResult {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	score := func(r *storage.AnalysisResult) float64 {
		s := r.Confidence
		if r.Error != "" {
			s -= 1
		}
		if r.DocType != "" {
			s += 0.1
		}
		// Prefer filled identity fields over inventing a flashy doc_type.
		s += 0.05 * float64(countFilled(r.Extracted))
		if strings.TrimSpace(r.Extracted["vendor"]) != "" {
			s += 0.05
		}
		if strings.TrimSpace(r.Summary) != "" {
			s += 0.05
		}
		return s
	}
	if score(b) > score(a) {
		return b
	}
	return a
}

func parseStructuredMeta(text string) map[string]string {
	out := map[string]string{}
	for _, m := range reMetaLine.FindAllStringSubmatch(text, -1) {
		if len(m) < 3 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(m[1]))
		key = strings.ReplaceAll(key, " ", "")
		val := cleanMetaValue(m[2])
		if val == "" {
			continue
		}
		out[key] = val
	}
	return out
}

func cleanMetaValue(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\"'")
	return strings.TrimSpace(s)
}

func mapTypLabel(label string) string {
	s := strings.ToLower(strings.TrimSpace(label))
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	switch s {
	case "rechnung", "rechnungen", "invoice", "invoices", "faktura", "factura", "facture":
		return "invoice"
	case "beleg", "quittung", "kassenbeleg", "receipt", "receipts":
		return "receipt"
	case "vertrag", "contract", "contracts":
		return "contract"
	case "brief", "letter", "anschreiben", "letters":
		return "letter"
	case "email", "e mail", "mail":
		return "email"
	case "ausweis", "id", "passport", "personalausweis":
		return "id"
	case "bank", "kontoauszug", "kontoauszüge", "bank statement", "bankstatement",
		"bank_statement", "account statement", "saldenmitteilung":
		return "bank"
	case "recruiting", "recruitment", "bewerbung", "lebenslauf", "cv",
		"kandidatendeckblatt", "deckblatt":
		return "recruiting"
	case "tax", "taxes", "steuer", "steuern", "bescheid", "finanzamt",
		"steuererklärung", "steuererklaerung", "voranmeldung":
		return "tax"
	case "angebot", "angebote", "offer", "quote", "quotation", "kostenvoranschlag",
		"notiz", "notizen", "note", "notes", "memo", "memos",
		"protokoll", "protokolle", "protocol", "minutes",
		"liste", "list", "table", "tabelle", "other", "sonstiges":
		return "other"
	default:
		return ""
	}
}

func filenameTypeHint(path string) string {
	low := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	base := filepath.Base(low)
	// Order matters: invoice/receipt before tax stems so "Rechnung … Steuer…" stays invoice.
	checks := []struct {
		sub string
		typ string
	}{
		{"lebenslauf", "recruiting"},
		{"/cv/", "recruiting"},
		{"cv_", "recruiting"},
		{"curriculum", "recruiting"},
		{"kandidatendeckblatt", "recruiting"},
		{"deckblatt", "recruiting"},
		{"axtera", "recruiting"},
		{"recruit", "recruiting"},
		{"bewerbung", "recruiting"},
		{"kontoauszug", "bank"},
		{"bank_statement", "bank"},
		{"bank statement", "bank"},
		{"account statement", "bank"},
		{"auszug_", "bank"},
		{"saldenmitteilung", "bank"},
		{"endrechnung", "invoice"},
		{"rechnung", "invoice"},
		{"invoice", "invoice"},
		{"quittung", "receipt"},
		{"kassenbeleg", "receipt"},
		{"receipt", "receipt"},
		{".eml", "email"},
		// Newsletters / tips from the tax advisor are not tax filings.
		{"/tipps/", "other"},
		{"tipps und wissenswertes", "other"},
		{"wissenswertes", "other"},
		{"rundschreiben", "other"},
		// Insurance applications / policies / mandates (not invoices or CVs).
		{"sepa-mandat", "other"},
		{"sepa_mandat", "other"},
		{"lastschriftmandat", "other"},
		{"versicherungsschein", "contract"},
		{"versicherungsbestaetigung", "contract"},
		{"versicherungsbestätigung", "contract"},
		{"haftpflicht", "contract"},
		{"hp_police", "contract"},
		{"hp_antrag", "contract"},
		{"besondere bedingungen", "contract"},
		{"vertragsinformationen", "contract"},
		{"mitteilung nach", "letter"},
		{"aktivierung", "other"},
		{"benutzerkonto", "other"},
		{"neukundenregistrierung", "other"},
		{"preisanpassung", "letter"},
		{"vollmachterteilung", "letter"},
		{"vollmachtenerteilung", "letter"},
		{"vollmachten zur", "letter"},
		{"/finanzamt/", "tax"},
		{"/gewerbesteuer/", "tax"},
		{"steuernummer", "tax"},
		{"steuererkl", "tax"},
		{"steuersachen", "tax"},
		{"voranmeldung", "tax"},
		{"einkommensteuer", "tax"},
		{"umsatzsteuer", "tax"},
		{"gewerbesteuer", "tax"},
		{"umstva", "tax"},
		{"bescheid", "tax"},
		{"einspruch", "tax"},
		{"dsgvo", "other"},
		{"datenschutz", "other"},
		{"informationspaket", "other"},
		{"lieferschein", "other"},
		{"antragsannahme", "other"},
		{"gewerbe-ab-anmeldung", "other"},
		{"gewerbeanmeldung", "other"},
		{"gewerbeabmeldung", "other"},
		{"gewerbeummeldung", "other"},
		{"angebot", "other"},
		{"kostenvoranschlag", "other"},
		{"notiz", "other"},
		{"memo", "other"},
		{"protokoll", "other"},
		{"offer", "other"},
		{"quote", "other"},
		{"kündigung", "letter"},
		{"kuendigung", "letter"},
		{"mahnung", "letter"},
		{"leasingvertrag", "contract"},
		{"rahmenvertrag", "contract"},
		{"vertrag", "contract"},
		{"contract", "contract"},
		{"brief", "letter"},
		{"letter", "letter"},
	}
	for _, c := range checks {
		if strings.Contains(low, c.sub) || strings.Contains(base, c.sub) {
			return c.typ
		}
	}
	return ""
}

// isNonDocumentAsset detects website/decorative media that should not run vision OCR.
func isNonDocumentAsset(path string) bool {
	low := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	if strings.Contains(low, "/website/") || strings.Contains(low, "/images/logos/") {
		return true
	}
	ext := filepath.Ext(low)
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".css", ".js", ".woff", ".woff2", ".ttf", ".eot", ".otf", ".cur":
		base := filepath.Base(low)
		for _, n := range []string{
			"logo", "slider", "placeholder", "icon", "arrow", "team-member",
			"timeline", "cover", "favicon", "sprite", "background", "bg.",
		} {
			if strings.Contains(base, n) {
				return true
			}
		}
		if strings.Contains(low, "/images/") || strings.Contains(low, "/css/") || strings.Contains(low, "/js/") {
			return true
		}
	}
	return false
}

// constrainDocType keeps specialized types only when typ/filename/heuristics support them.
func constrainDocType(docType, explicit, fileHint, hint, path, blob string) string {
	switch docType {
	case "bank", "recruiting", "tax":
		if explicit == docType || fileHint == docType || hint == docType {
			return docType
		}
		low := strings.ToLower(blob + " " + filepath.Base(path))
		if keywordHits(low, docType) >= 1 {
			return docType
		}
		lowPath := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
		kind := documentKindFromPath(lowPath, filepath.Base(lowPath))
		if docType == "bank" && kind == "kontoauszug" {
			return docType
		}
		if docType == "recruiting" && (kind == "kandidatendeckblatt" || kind == "recruiting") {
			return docType
		}
		if docType == "tax" && (kind == "letter_tax" || kind == "tax") {
			return docType
		}
		return "other"
	default:
		return docType
	}
}

func heuristicDocType(text, filename string) string {
	low := strings.ToLower(text + " " + filename)
	// Don't treat folder names alone; require text hits for invoice when filename is ambiguous.
	scores := map[string]int{
		"invoice":    keywordHits(low, "invoice"),
		"receipt":    keywordHits(low, "receipt"),
		"contract":   keywordHits(low, "contract"),
		"letter":     keywordHits(low, "letter"),
		"email":      keywordHits(low, "email"),
		"id":         keywordHits(low, "id"),
		"bank":       keywordHits(low, "bank"),
		"recruiting": keywordHits(low, "recruiting"),
		"tax":        keywordHits(low, "tax"),
	}
	best, bestN := "", 0
	for k, n := range scores {
		if n > bestN {
			best, bestN = k, n
		}
	}
	if bestN >= 1 {
		return best
	}
	return ""
}

func keywordHits(low, kind string) int {
	var words []string
	switch kind {
	case "invoice":
		words = []string{
			"rechnung", "rechnungsnr", "invoice", "faktura", "factura", "facture",
			"fattura", "factuur", "τιμολόγιο", "fatura", "рахунок", "фактура", "فاتورة",
			"ust-id", "ust id", "mwst", "net amount", "bruttobetrag",
		}
	case "receipt":
		words = []string{
			"quittung", "kassenbon", "kassenbeleg", "receipt", "kassenbeleg",
			"kvittering", "paragon", "chitanță", "إيصال", "kvitto",
		}
	case "contract":
		words = []string{"vertrag", "contract", "contrat", "contratto", "σύμβαση", "sözleşme", "договір", "عقد"}
	case "letter":
		words = []string{"sehr geehrte", "dear sir", "dear madam", "anschreiben", "betreff:"}
	case "email":
		words = []string{"from:", "to:", "subject:", "absender:", "empfänger:"}
	case "id":
		words = []string{"personalausweis", "reisepass", "passport", "identity card", "kimlik", "ταυτότητα", "هوية"}
	case "bank":
		words = []string{
			"kontoauszug", "saldenmitteilung", "bank statement", "account statement",
			"statement of account", "auszugsdatum", "anfangssaldo", "endsaldo",
			"schlussaldo", "buchungstag", "wertstellung",
		}
	case "recruiting":
		words = []string{
			"lebenslauf", "curriculum vitae", "kandidatendeckblatt", "bewerbung",
			"recruiting", "candidate", "freelancer", "deckblatt",
		}
	case "tax":
		words = []string{
			"finanzamt", "steuerbescheid", "steuererklärung", "einkommensteuer",
			"umsatzsteuer", "gewerbesteuer", "voranmeldung", "steuernummer",
			"tax return", "tax notice", "vat return",
		}
	}
	n := 0
	for _, w := range words {
		if strings.Contains(low, w) {
			n++
		}
	}
	return n
}

func weakVendor(old, neu string) bool {
	o := strings.ToLower(strings.TrimSpace(old))
	return o == "" || o == "acme" || o == "vendor" || o == "unknown" || len(neu) > len(old)+2
}

func weakInvoiceNumber(old, neu string) bool {
	o := strings.TrimSpace(old)
	if o == "" {
		return true
	}
	// Model often picks "#0854" from "Dokument #0854" instead of Seriennummer.
	if strings.HasPrefix(o, "#") {
		return true
	}
	if re := regexp.MustCompile(`^\d{3,4}$`); re.MatchString(o) {
		return true
	}
	return strings.HasPrefix(strings.ToUpper(neu), "SN-") && !strings.HasPrefix(strings.ToUpper(o), "SN-")
}

func weakAmount(old, neu string) bool {
	o := normalizeAmount(old)
	n := normalizeAmount(neu)
	if o == "" {
		return true
	}
	// Prefer values without currency litter / fewer commas.
	if strings.ContainsAny(old, "€$") && !strings.ContainsAny(neu, "€$") {
		return true
	}
	if strings.Count(old, ",") >= 2 && strings.Count(neu, ",") == 0 {
		return true
	}
	return n != "" && o != n && looksBrokenAmount(old)
}

func looksBrokenAmount(s string) bool {
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, "€$") {
		return true
	}
	// 17,493,00 style left unnormalized
	parts := strings.Split(s, ",")
	return len(parts) == 3 && len(parts[2]) == 2
}

func firstMatch(re *regexp.Regexp, s string, group int) string {
	m := re.FindStringSubmatch(s)
	if len(m) <= group {
		return ""
	}
	return strings.TrimSpace(m[group])
}

func firstDate(s string) string {
	if m := reDateISO.FindStringSubmatch(s); len(m) == 4 {
		return m[1] + "-" + m[2] + "-" + m[3]
	}
	if m := reDateDE.FindStringSubmatch(s); len(m) == 4 {
		d, mo, y := pad2(m[1]), pad2(m[2]), m[3]
		return y + "-" + mo + "-" + d
	}
	if m := reGermanMonthDate.FindStringSubmatch(s); len(m) == 4 {
		if mo := germanMonth(m[2]); mo != "" {
			return m[3] + "-" + mo + "-" + pad2(m[1])
		}
	}
	return ""
}

func looksGermanDocument(blob, path string) bool {
	low := strings.ToLower(blob + " " + path)
	for _, w := range []string{"rechnung", "beleg", "gmbh", "betrag", "rechnungsnummer", "sehr geehrte"} {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

func germanMonth(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "januar":
		return "01"
	case "februar":
		return "02"
	case "märz", "maerz":
		return "03"
	case "april":
		return "04"
	case "mai":
		return "05"
	case "juni":
		return "06"
	case "juli":
		return "07"
	case "august":
		return "08"
	case "september":
		return "09"
	case "oktober":
		return "10"
	case "november":
		return "11"
	case "dezember":
		return "12"
	default:
		return ""
	}
}

func invoiceNumberFromText(blob string) string {
	if v := firstMatch(reInvoiceDE, blob, 1); looksLikeInvoiceNumber(v) {
		return v
	}
	if v := firstMatch(reInvoiceTilde, blob, 1); looksLikeInvoiceNumber(v) {
		return v
	}
	if subj := emlHeader(blob, "Subject"); subj != "" {
		if v := firstMatch(reInvoiceSubject, subj, 1); looksLikeInvoiceNumber(v) {
			return v
		}
		for _, tok := range strings.Fields(subj) {
			tok = strings.Trim(tok, ".,;:()[]")
			if looksLikeInvoiceNumber(tok) {
				return tok
			}
		}
	}
	return invoiceNumberAfterLabel(blob)
}

func receiptNumberFromText(blob string) string {
	re := regexp.MustCompile(`(?i)belegnummer\s*[:.\s#]*([A-Z0-9][-A-Z0-9/.]{2,24})`)
	if v := firstMatch(re, blob, 1); looksLikeInvoiceNumber(v) {
		return v
	}
	lines := strings.Split(blob, "\n")
	for i, line := range lines {
		if !strings.Contains(strings.ToLower(line), "belegnummer") {
			continue
		}
		for _, next := range lines[i:] {
			fields := strings.Fields(next)
			if len(fields) == 0 {
				continue
			}
			last := strings.Trim(fields[len(fields)-1], ".,;")
			if looksLikeInvoiceNumber(last) {
				return last
			}
		}
	}
	return ""
}

func invoiceNumberAfterLabel(blob string) string {
	lines := strings.Split(blob, "\n")
	for i, line := range lines {
		low := strings.ToLower(line)
		if !strings.Contains(low, "rechnungsnummer") && !strings.Contains(low, "invoice number") && !strings.Contains(low, "belegnummer") {
			continue
		}
		for _, next := range lines[i+1:] {
			fields := strings.Fields(next)
			if len(fields) == 0 {
				continue
			}
			if looksLikeInvoiceNumber(fields[0]) {
				return fields[0]
			}
			break
		}
	}
	return ""
}

func vendorFromLetterhead(blob string) string {
	for _, line := range strings.Split(blob, "\n") {
		m := reCompanyVendor.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		name := cleanVendorName(m[1])
		if name == "" {
			continue
		}
		return name
	}
	return ""
}

func applyEMLHeaders(res *storage.AnalysisResult, blob, path string) {
	if res == nil || !strings.HasSuffix(strings.ToLower(path), ".eml") {
		return
	}
	if v := emlHeader(blob, "Date"); v != "" {
		if d := normalizeDateValue(v); d != "" && strings.TrimSpace(res.Extracted["date"]) == "" {
			res.Extracted["date"] = d
		}
	}
	from := emlDisplayName(emlHeader(blob, "From"))
	if from != "" && weakVendorName(res.Extracted["vendor"]) {
		res.Extracted["vendor"] = from
	}
}

func emlHeader(blob, key string) string {
	want := strings.ToLower(key)
	for _, m := range reEMLHeader.FindAllStringSubmatch(blob, -1) {
		if len(m) == 3 && strings.ToLower(m[1]) == want {
			return strings.TrimSpace(m[2])
		}
	}
	return ""
}

func emlPreferredTitle(res *storage.AnalysisResult, blob, path string) string {
	if res == nil || !strings.HasSuffix(strings.ToLower(path), ".eml") {
		return ""
	}
	fileTitle := titleFromFilename(path)
	subj := emlHeader(blob, "Subject")
	switch res.DocType {
	case "invoice", "receipt":
		if strings.TrimSpace(res.Extracted["vendor"]) != "" || strings.TrimSpace(res.Extracted["invoice_number"]) != "" {
			return ""
		}
	}
	if subj != "" && (res.Title == "" || res.Title == fileTitle || isGenericTitle(res.Title) || looksLikeMailFileTitle(res.Title, fileTitle)) {
		return subj
	}
	return ""
}

func cleanVendorName(s string) string {
	name := strings.Join(strings.Fields(s), " ")
	fields := strings.Fields(name)
	if len(fields) > 1 && len(fields[0]) == 4 && fields[0][0] == '2' {
		name = strings.Join(fields[1:], " ")
	}
	if weakVendorName(name) {
		return ""
	}
	return name
}

func weakVendorName(s string) bool {
	name := strings.TrimSpace(s)
	if name == "" || len(name) > 80 || strings.Contains(name, "@") {
		return true
	}
	low := strings.ToLower(name)
	for _, bad := range []string{"grüße", "gruesse", "freundliche", "mit freundlichen", "sehr geehrte", "danke"} {
		if strings.Contains(low, bad) {
			return true
		}
	}
	if len(strings.Fields(name)) > 8 {
		return true
	}
	return false
}

func looksLikeMailFileTitle(title, fileTitle string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	f := strings.ToLower(strings.TrimSpace(fileTitle))
	return t != "" && (t == f || strings.Contains(f, t) || strings.Contains(t, f))
}

func emlDisplayName(from string) string {
	from = strings.TrimSpace(from)
	if from == "" {
		return ""
	}
	if i := strings.Index(from, "<"); i > 0 {
		name := strings.Trim(strings.TrimSpace(from[:i]), `"'`)
		if name != "" && !strings.Contains(name, "@") {
			return name
		}
		from = strings.Trim(from[i+1:], "> ")
	}
	return vendorFromAddress(from)
}

func vendorFromAddress(addr string) string {
	addr = strings.TrimSpace(addr)
	at := strings.LastIndex(addr, "@")
	if at < 0 || at+1 >= len(addr) {
		return ""
	}
	domain := strings.ToLower(addr[at+1:])
	domain = strings.TrimPrefix(domain, "www.")
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return ""
	}
	label := parts[len(parts)-2]
	if label == "co" && len(parts) >= 3 {
		label = parts[len(parts)-3]
	}
	label = strings.ReplaceAll(label, "-", " ")
	fields := strings.Fields(label)
	for i, f := range fields {
		if f == "" {
			continue
		}
		fields[i] = strings.ToUpper(f[:1]) + f[1:]
	}
	return strings.Join(fields, " ")
}

func normalizeDateValue(s string) string {
	s = strings.TrimSpace(s)
	if m := reDateISO.FindStringSubmatch(s); len(m) == 4 {
		return m[1] + "-" + m[2] + "-" + m[3]
	}
	if m := reDateDE.FindStringSubmatch(s); len(m) == 4 {
		return m[3] + "-" + pad2(m[2]) + "-" + pad2(m[1])
	}
	return ""
}

func firstCurrency(s string) string {
	m := reCurrency.FindStringSubmatch(s)
	if len(m) == 0 {
		return ""
	}
	tok := m[0]
	switch {
	case tok == "€" || strings.EqualFold(tok, "EUR"):
		return "EUR"
	case tok == "$" || strings.EqualFold(tok, "USD"):
		return "USD"
	default:
		return strings.ToUpper(tok)
	}
}

func normalizeIBAN(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if len(out) < 15 || len(out) > 34 {
		return ""
	}
	if len(out) < 4 || !unicode.IsLetter(rune(out[0])) || !unicode.IsLetter(rune(out[1])) {
		return ""
	}
	cc := out[:2]
	// Reject OCR junk (PS880ZERTIFIZIERT, OE… instead of AT…).
	switch cc {
	case "DE", "AT", "CH", "LI", "LU", "NL", "BE", "FR", "IT", "ES", "PT", "IE",
		"GB", "PL", "CZ", "SK", "HU", "RO", "BG", "HR", "SI", "SE", "NO", "DK",
		"FI", "EE", "LV", "LT", "GR", "CY", "MT", "IS", "TR", "UA":
		// ok
	default:
		return ""
	}
	if !unicode.IsDigit(rune(out[2])) || !unicode.IsDigit(rune(out[3])) {
		return ""
	}
	return out
}

func looksLikeAmount(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	// Reject labels / dates mistaken for amounts (BRUTTO, 10/2016, …).
	if strings.ContainsAny(s, "/:") {
		return false
	}
	letters := 0
	digits := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits == 0 || letters > 0 {
		return false
	}
	return true
}

func looksLikeInvoiceNumber(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 2 || len(s) > 40 {
		return false
	}
	if strings.HasSuffix(s, ".") || strings.Contains(s, " ") {
		return false
	}
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	// Real invoice ids almost always contain a digit (R-00198, SN-10854, GL-30752).
	return digits > 0
}

func looksLikeDate(s string) bool {
	s = strings.TrimSpace(s)
	if reDateISO.MatchString(s) {
		m := reDateISO.FindStringSubmatch(s)
		if len(m) == 4 && m[2] != "00" && m[3] != "00" {
			return true
		}
		return false
	}
	// Allow YYYY or YYYY-MM from weak model output only if month valid.
	if ok, _ := regexp.MatchString(`^(19|20)\d{2}(-(0[1-9]|1[0-2]))?$`, s); ok {
		return true
	}
	return false
}

func normalizeAmount(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	// Strip currency litter.
	s = strings.TrimSuffix(s, "€")
	s = strings.TrimSuffix(strings.ToUpper(s), "EUR")
	s = strings.TrimSuffix(s, "$")
	s = strings.TrimSuffix(s, "USD")
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "€$")

	// 17,493,00 or 1.234.567,89 (EU thousands + decimal comma)
	if strings.Count(s, ",") >= 1 && !strings.Contains(s, ".") {
		parts := strings.Split(s, ",")
		if len(parts) >= 2 && len(parts[len(parts)-1]) == 2 {
			dec := parts[len(parts)-1]
			intPart := strings.Join(parts[:len(parts)-1], "")
			return intPart + "." + dec
		}
	}
	// 1.234,56 → 1234.56 ; 1,234.56 stays
	if strings.Contains(s, ",") && strings.Contains(s, ".") {
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	} else if strings.Contains(s, ",") {
		parts := strings.Split(s, ",")
		if len(parts) == 2 && len(parts[1]) == 2 {
			s = parts[0] + "." + parts[1]
		}
	}
	return s
}

func normalizeExtracted(m map[string]string) {
	if m == nil {
		return
	}
	if v := strings.TrimSpace(m["iban"]); v != "" {
		if n := normalizeIBAN(v); n != "" {
			m["iban"] = n
		} else {
			m["iban"] = ""
		}
	}
	if v := strings.TrimSpace(m["amount"]); v != "" {
		n := normalizeAmount(v)
		if !looksLikeAmount(n) {
			m["amount"] = ""
		} else {
			m["amount"] = n
		}
	}
	if v := strings.TrimSpace(m["date"]); v != "" {
		if !looksLikeDate(v) {
			m["date"] = ""
		}
	}
	if v := strings.TrimSpace(m["invoice_number"]); v != "" && !looksLikeInvoiceNumber(v) {
		m["invoice_number"] = ""
	}
	for _, k := range []string{"vendor", "customer", "invoice_number", "currency"} {
		m[k] = strings.TrimSpace(m[k])
	}
	if c := m["currency"]; c != "" {
		cu := strings.ToUpper(c)
		cu = strings.ReplaceAll(cu, "€", "EUR")
		if cu == "$" {
			cu = "USD"
		}
		m["currency"] = cu
	}
}

func countFilled(m map[string]string) int {
	n := 0
	for _, v := range m {
		if strings.TrimSpace(v) != "" {
			n++
		}
	}
	return n
}

func calibrateConfidence(model float64, docType string, filled int, hintAgree bool) float64 {
	c := model
	if c <= 0 {
		c = 0.4
	}
	if docType != "" && docType != "other" {
		c += 0.05
	}
	if filled >= 3 {
		c += 0.1
	} else if filled >= 1 {
		c += 0.05
	}
	if hintAgree {
		c += 0.05
	}
	if c > 1 {
		c = 1
	}
	if c < 0 {
		c = 0
	}
	return float64(int(c*100+0.5)) / 100
}

func pad2(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}
