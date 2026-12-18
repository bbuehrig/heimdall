package skald

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	einvoice "github.com/dotwavehq/go-einvoice"
	"github.com/dotwavehq/go-einvoice/cii"
	"github.com/dotwavehq/go-einvoice/zugferd"
	"github.com/jung-kurt/gofpdf"
	"github.com/shopspring/decimal"
)

// renderAndWrite builds PDF/A+ZUGFeRD and extracted XML under output_dir.
func (s *Service) renderAndWrite(inv Invoice) (Artifacts, error) {
	if inv.SellerSnap == nil || inv.CustomerSnap == nil {
		return Artifacts{}, fmt.Errorf("%w: missing snapshots", ErrValidation)
	}
	year := parseYear(inv.IssueDate, time.Now().Year())
	relDir := filepath.Join(s.EffectiveOutputDir(), fmt.Sprintf("%04d", year))
	absDir := filepath.Join(s.watchRoot, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return Artifacts{}, err
	}

	safeName := invoiceArtifactBaseName(inv)
	pdfRel := filepath.ToSlash(filepath.Join(relDir, safeName+".pdf"))
	xmlRel := filepath.ToSlash(filepath.Join(relDir, safeName+".xml"))
	pdfAbs := filepath.Join(s.watchRoot, filepath.FromSlash(pdfRel))
	xmlAbs := filepath.Join(s.watchRoot, filepath.FromSlash(xmlRel))

	tmpDir, err := os.MkdirTemp("", "heimdall-skald-*")
	if err != nil {
		return Artifacts{}, err
	}
	defer os.RemoveAll(tmpDir)

	visualPDF := filepath.Join(tmpDir, "visual.pdf")
	if err := renderVisualPDF(visualPDF, inv, false, s.watchRoot); err != nil {
		return Artifacts{}, fmt.Errorf("pdf: %w", err)
	}

	xmlBytes, err := buildXRechnungXML(inv)
	if err != nil {
		return Artifacts{}, fmt.Errorf("xrechnung: %w", err)
	}

	hybridTmp := filepath.Join(tmpDir, "hybrid.pdf")
	if err := zugferd.EmbedXML(visualPDF, xmlBytes, hybridTmp); err != nil {
		return Artifacts{}, fmt.Errorf("zugferd embed: %w", err)
	}

	// Approved artifacts are frozen (read-only) on disk.
	if err := copyFile(hybridTmp, pdfAbs); err != nil {
		return Artifacts{}, err
	}
	if err := writeFrozenFile(xmlAbs, xmlBytes); err != nil {
		return Artifacts{}, err
	}
	return Artifacts{PDF: pdfRel, XML: xmlRel}, nil
}

// PreviewPDF renders a visual preview (no number burn). Drafts get an ENTWURF
// watermark and use live seller/customer data. Approved/immutable invoices
// return their frozen on-disk PDF and reject overrides.
func (s *Service) PreviewPDF(id string, override *Invoice) ([]byte, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return nil, err
	}
	frozen := inv.Immutable || inv.Status != StatusDraft
	if frozen {
		if override != nil {
			return nil, ErrImmutable
		}
		if inv.Artifacts.PDF != "" {
			if data, err := os.ReadFile(s.ArtifactAbsPath(inv.Artifacts.PDF)); err == nil {
				return data, nil
			}
		}
		s.ensureInvoiceTimeDetails(&inv)
		return s.renderVisualPreviewBytes(inv, false)
	}

	if override != nil {
		// Apply editable fields from client without mutating the store.
		inv.CustomerID = firstNonEmpty(override.CustomerID, inv.CustomerID)
		inv.Lines = override.Lines
		inv.Currency = firstNonEmpty(override.Currency, inv.Currency)
		inv.IssueDate = firstNonEmpty(override.IssueDate, inv.IssueDate)
		inv.DueDate = override.DueDate
		if override.PaymentTermsDays > 0 {
			inv.PaymentTermsDays = override.PaymentTermsDays
			if due := dueDateFromIssue(inv.IssueDate, inv.PaymentTermsDays); due != "" {
				inv.DueDate = due
			}
		}
		inv.DeliveryDate = override.DeliveryDate
		inv.PeriodStart = override.PeriodStart
		inv.PeriodEnd = override.PeriodEnd
		inv.Subject = override.Subject
		inv.Greeting = override.Greeting
		inv.BuyerReference = override.BuyerReference
		inv.Note = override.Note
		if len(override.TimeDetails) > 0 {
			inv.TimeDetails = override.TimeDetails
		} else {
			// Lines may reference different time entries than the stored draft.
			inv.TimeDetails = nil
		}
		if tot, err := ComputeTotals(inv.Lines); err == nil {
			inv.Totals = tot
		}
	}

	// Drafts always use live seller/customer data.
	seller, err := s.store.GetSeller()
	if err != nil {
		return nil, err
	}
	customer, err := s.store.GetCustomer(inv.CustomerID)
	if err != nil {
		return nil, err
	}
	sc, cc := seller, customer
	inv.SellerSnap = &sc
	inv.CustomerSnap = &cc

	s.ensureInvoiceTimeDetails(&inv)
	return s.renderVisualPreviewBytes(inv, true)
}

// renderVisualPreviewBytes builds an in-memory visual PDF for draft or imported invoices.
func (s *Service) renderVisualPreviewBytes(inv Invoice, draft bool) ([]byte, error) {
	if inv.SellerSnap == nil {
		seller, err := s.store.GetSeller()
		if err != nil {
			return nil, err
		}
		sc := seller
		inv.SellerSnap = &sc
	}
	if inv.CustomerSnap == nil {
		customer, err := s.store.GetCustomer(inv.CustomerID)
		if err != nil {
			return nil, err
		}
		cc := customer
		inv.CustomerSnap = &cc
	}
	if inv.Number == "" {
		inv.Number = "ENTWURF"
	}
	if len(inv.Lines) == 0 {
		return nil, fmt.Errorf("%w: at least one line required for preview", ErrValidation)
	}
	if inv.Totals.Gross == "" {
		tot, err := ComputeTotals(inv.Lines)
		if err != nil {
			return nil, err
		}
		inv.Totals = tot
	}

	tmpDir, err := os.MkdirTemp("", "heimdall-skald-preview-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)
	path := filepath.Join(tmpDir, "preview.pdf")
	if err := renderVisualPDF(path, inv, draft, s.watchRoot); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFrozenFile(dst, data)
}

// writeFrozenFile writes a read-only file, replacing any previous (read-only) copy.
func writeFrozenFile(path string, data []byte) error {
	_ = os.Remove(path)
	if err := os.WriteFile(path, data, 0o444); err != nil {
		return err
	}
	return os.Chmod(path, 0o444)
}

func buildXRechnungXML(inv Invoice) ([]byte, error) {
	seller := inv.SellerSnap
	buyer := inv.CustomerSnap
	if seller == nil || buyer == nil {
		return nil, errors.New("missing party snapshots")
	}

	issue, err := parseDate(inv.IssueDate)
	if err != nil {
		return nil, err
	}
	due := issue
	if inv.DueDate != "" {
		due, err = parseDate(inv.DueDate)
		if err != nil {
			return nil, err
		}
	}
	delivery := issue
	if inv.DeliveryDate != "" {
		delivery, err = parseDate(inv.DeliveryDate)
		if err != nil {
			return nil, err
		}
	}

	lines := make([]einvoice.LineItem, 0, len(inv.Lines))
	for _, l := range inv.Lines {
		qty, err := parseDec(l.Quantity)
		if err != nil {
			return nil, err
		}
		price, err := parseDec(l.UnitPrice)
		if err != nil {
			return nil, err
		}
		if disc, _ := parseDec(l.DiscountPct); disc.IsPositive() {
			price = price.Sub(price.Mul(disc).Div(decimal.NewFromInt(100))).Round(4)
		}
		rate, err := parseDec(l.TaxRate)
		if err != nil {
			return nil, err
		}
		lines = append(lines, einvoice.LineItem{
			Description: l.Description,
			Quantity:    qty,
			UnitCode:    NormalizeUnit(l.Unit),
			UnitPrice:   price,
			TaxCategory: mapTaxCategory(l.TaxCategory),
			TaxRate:     rate,
		})
	}

	means := seller.PaymentMeansCode
	if means == "" {
		means = "30"
	}
	doc := einvoice.Invoice{
		Number:         inv.Number,
		IssueDate:      issue,
		DueDate:        due,
		DeliveryDate:   delivery,
		BuyerReference: firstNonEmpty(inv.BuyerReference, buyer.BuyerReference, "NA"),
		Currency:       inv.Currency,
		Note:           firstNonEmpty(inv.Subject, inv.Note),
		Seller: einvoice.Party{
			Name:              seller.Name,
			Street:            seller.Street,
			City:              seller.City,
			PostalCode:        seller.PostalCode,
			CountryCode:       seller.CountryCode,
			VATID:             seller.VATID,
			ElectronicAddress: seller.Email,
			Contact: &einvoice.Contact{
				Name:  firstNonEmpty(seller.ContactName, seller.Name),
				Phone: seller.Phone,
				Email: seller.Email,
			},
		},
		Buyer: einvoice.Party{
			Name:              buyer.Name,
			Street:            buyer.Street,
			City:              buyer.City,
			PostalCode:        buyer.PostalCode,
			CountryCode:       buyer.CountryCode,
			VATID:             buyer.VATID,
			ElectronicAddress: buyer.Email,
		},
		Payment: einvoice.Payment{
			IBAN:             seller.IBAN,
			BIC:              seller.BIC,
			PaymentMeansCode: means,
		},
		LineItems: lines,
	}

	ser := cii.NewSerializer()
	return ser.Serialize(&doc)
}

func mapTaxCategory(c string) einvoice.TaxCategory {
	switch strings.ToUpper(strings.TrimSpace(c)) {
	case "Z":
		return einvoice.CategoryZero
	case "E":
		return einvoice.CategoryExempt
	case "AE":
		return einvoice.CategoryReverseCharge
	default:
		return einvoice.CategoryStandard
	}
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("date %q: %w", s, err)
	}
	return t, nil
}

func sanitizeFileName(s string) string {
	s = strings.TrimSpace(s)
	repl := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-",
		" ", "_", "\t", "_",
		"ä", "ae", "ö", "oe", "ü", "ue", "Ä", "Ae", "Ö", "Oe", "Ü", "Ue", "ß", "ss",
	)
	s = repl.Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._")
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	if out == "" {
		return "invoice"
	}
	return out
}

// invoiceArtifactBaseName builds:
// Rechnung_{number}_{recipient}_{YYYY-MM-DD}
func invoiceArtifactBaseName(inv Invoice) string {
	num := sanitizeFileName(firstNonEmpty(inv.Number, inv.ID))
	recipient := "Empfaenger"
	if inv.CustomerSnap != nil && strings.TrimSpace(inv.CustomerSnap.Name) != "" {
		recipient = sanitizeFileName(inv.CustomerSnap.Name)
	}
	date := strings.TrimSpace(inv.IssueDate)
	if len(date) != 10 {
		date = time.Now().Format("2006-01-02")
	}
	return sanitizeFileName(fmt.Sprintf("Rechnung_%s_%s_%s", num, recipient, date))
}

// invoiceDocumentTitle is the searchable/display title:
// "Rechnung {number} {customer} {YYYY-MM-DD}"
func invoiceDocumentTitle(inv Invoice) string {
	parts := []string{"Rechnung"}
	if n := strings.TrimSpace(inv.Number); n != "" {
		parts = append(parts, n)
	}
	if inv.CustomerSnap != nil {
		if c := strings.TrimSpace(inv.CustomerSnap.Name); c != "" {
			parts = append(parts, c)
		}
	}
	if d := strings.TrimSpace(inv.IssueDate); d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}

func fmtDEDate(yyyyMmDd string) string {
	if len(yyyyMmDd) != 10 {
		return yyyyMmDd
	}
	return yyyyMmDd[8:10] + "." + yyyyMmDd[5:7] + "." + yyyyMmDd[0:4]
}

// fmtTaxRate shows 19 instead of 19.00 (keeps decimals only when needed).
func fmtTaxRate(s string) string {
	d, err := parseDec(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	if d.Equal(d.Truncate(0)) {
		return d.StringFixed(0)
	}
	return strings.TrimRight(strings.TrimRight(d.StringFixed(2), "0"), ".")
}

func fmtMoney(s, currency string) string {
	d, err := parseDec(s)
	if err != nil {
		return s
	}
	// German style: 12600.00 -> 12.600,00
	neg := d.IsNegative()
	if neg {
		d = d.Neg()
	}
	fixed := d.StringFixed(2)
	parts := strings.Split(fixed, ".")
	intPart := parts[0]
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	out := b.String() + "," + parts[1]
	if neg {
		out = "-" + out
	}
	cur := currency
	if cur == "" {
		cur = "EUR"
	}
	if cur == "EUR" {
		return "€ " + out
	}
	return out + " " + cur
}

func formatPeriod(start, end, delivery string) string {
	if start != "" && end != "" {
		return fmtDEDate(start) + " –\n" + fmtDEDate(end)
	}
	if start != "" {
		return fmtDEDate(start)
	}
	if delivery != "" {
		return fmtDEDate(delivery)
	}
	return "—"
}

func unitDisplay(u string) string {
	switch NormalizeUnit(u) {
	case "DAY":
		return "Tag(e)"
	case "MON":
		return "Monat(e)"
	default:
		return UnitLabel(u)
	}
}

func filterEmpty(parts []string) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && !strings.HasSuffix(p, ":") {
			out = append(out, p)
		}
	}
	return out
}

func prefix(label, val string) string {
	if strings.TrimSpace(val) == "" {
		return ""
	}
	return label + val
}

// fmtHM formats minutes as H:MM (Stunden:Minuten).
func fmtHM(minutes int) string {
	if minutes < 0 {
		minutes = 0
	}
	return fmt.Sprintf("%d:%02d", minutes/60, minutes%60)
}

func sellerHasLayoutPrefs(s *Seller) bool {
	return s.IntroText != "" || s.PaymentText != "" || s.ClosingName != "" ||
		s.BankName != "" || s.Website != "" || s.ShowLogo || s.AccentColor != ""
}

// writeFooterColumn prints lines with the first line bold (company / section title).
func writeFooterColumn(pdf *gofpdf.Fpdf, x, y, w float64, lines []string) {
	if len(lines) == 0 {
		return
	}
	setPDFFont(pdf, "B", 6.5)
	pdf.SetXY(x, y)
	pdf.MultiCell(w, 3.0, lines[0], "", "L", false)
	if len(lines) == 1 {
		return
	}
	setPDFFont(pdf, "", 6.5)
	pdf.SetXY(x, pdf.GetY())
	pdf.MultiCell(w, 3.0, strings.Join(lines[1:], "\n"), "", "L", false)
}

// drawFoldMarks draws DIN 5008 Form B fold marks (105 / 210 mm) and the hole mark (148.5 mm).
func drawFoldMarks(pdf *gofpdf.Fpdf) {
	pdf.SetDrawColor(120, 120, 120)
	pdf.SetLineWidth(0.2)
	pdf.Line(0, 105, 5, 105)
	pdf.Line(0, 210, 5, 210)
	pdf.Line(0, 148.5, 8, 148.5)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.2)
}

// renderVisualPDF draws a DIN 5008 Form B invoice (UTF-8 fonts) plus an optional
// Abgerechnete Zeiten page when inv.TimeDetails is set.
func renderVisualPDF(path string, inv Invoice, draft bool, watchRoot string) error {
	seller := inv.SellerSnap
	buyer := inv.CustomerSnap
	if seller == nil || buyer == nil {
		return fmt.Errorf("missing party snapshots")
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(invoiceDocumentTitle(inv), false)
	pdf.SetSubject(invoiceDocumentTitle(inv), false)
	pdf.SetAuthor(seller.Name, false)
	pdf.SetCreator("Heimdall SKALD", false)
	if err := registerPDFFonts(pdf); err != nil {
		return fmt.Errorf("fonts: %w", err)
	}

	const (
		marginL = 25.0 // DIN 5008: 25 mm left
		marginR = 20.0
		marginT = 12.0
		pageW   = 210.0
	)
	contentW := pageW - marginL - marginR

	pdf.SetMargins(marginL, marginT, marginR)
	pdf.SetAutoPageBreak(true, 36)
	pdf.AddPage()

	drawWatermark := func() {
		if !draft {
			return
		}
		setPDFFont(pdf, "B", 60)
		pdf.SetTextColor(215, 215, 215)
		pdf.TransformBegin()
		pdf.TransformRotate(35, 105, 150)
		pdf.Text(50, 160, "ENTWURF")
		pdf.TransformEnd()
		pdf.SetTextColor(0, 0, 0)
	}
	drawWatermark()
	drawFoldMarks(pdf)

	// Logo top-left (optional)
	logoH := 0.0
	if seller.ShowLogo || strings.TrimSpace(seller.LogoRelPath) != "" {
		if abs, ok := resolveAsset(watchRoot, seller.LogoRelPath); ok {
			if h, err := placeImage(pdf, abs, marginL, marginT, 55, 26); err == nil {
				logoH = h
			}
		}
	}
	_ = logoH

	// Title top-right
	setPDFFont(pdf, "B", 16)
	pdf.SetXY(marginL, marginT)
	pdf.CellFormat(contentW, 8, "Rechnung", "", 0, "R", false, 0, "")

	// DIN 5008 Form B address field: 45 mm from top, 85 x 45 mm.
	const addrTop = 45.0
	const addrW = 85.0
	showSender := seller.ShowSenderLine
	if seller.Name != "" && !sellerHasLayoutPrefs(seller) {
		showSender = true
	}
	if showSender {
		setPDFFont(pdf, "", 6.5)
		pdf.SetTextColor(90, 90, 90)
		line := strings.Join(filterEmpty([]string{
			seller.Name, seller.Street, strings.TrimSpace(seller.PostalCode + " " + seller.City),
		}), " · ")
		pdf.SetXY(marginL, addrTop+1)
		pdf.CellFormat(addrW, 3.5, line, "", 0, "L", false, 0, "")
		pdf.SetDrawColor(120, 120, 120)
		pdf.SetLineWidth(0.1)
		pdf.Line(marginL, addrTop+5, marginL+addrW, addrTop+5)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)
		pdf.SetTextColor(0, 0, 0)
	}

	setPDFFont(pdf, "", 10)
	pdf.SetXY(marginL, addrTop+7)
	pdf.MultiCell(addrW, 4.6, strings.Join(filterEmpty([]string{
		buyer.Name, buyer.Street, strings.TrimSpace(buyer.PostalCode + " " + buyer.City),
	}), "\n"), "", "L", false)

	// Meta block (Bezugszeichenzeile starts ~98.5 mm)
	metaY := 98.5
	cols := []struct {
		label string
		val   string
		w     float64
	}{
		{"Betreff", firstNonEmpty(inv.Subject, "–"), 44},
		{"Rechnungsnummer", firstNonEmpty(inv.Number, "–"), 32},
		{"Kundennummer", firstNonEmpty(buyer.Number, "–"), 26},
		{"Leistungszeitraum", formatPeriod(inv.PeriodStart, inv.PeriodEnd, inv.DeliveryDate), 36},
		{"Datum", fmtDEDate(inv.IssueDate), 27},
	}
	setPDFFont(pdf, "", 7)
	pdf.SetTextColor(100, 100, 100)
	x := marginL
	for _, c := range cols {
		pdf.SetXY(x, metaY)
		pdf.Cell(c.w, 4, c.label)
		x += c.w
	}
	pdf.SetTextColor(0, 0, 0)
	setPDFFont(pdf, "", 8.5)
	x = marginL
	metaEnd := metaY + 4
	for _, c := range cols {
		pdf.SetXY(x, metaY+4)
		pdf.MultiCell(c.w-2, 4, c.val, "", "L", false)
		if yy := pdf.GetY(); yy > metaEnd {
			metaEnd = yy
		}
		x += c.w
	}
	y := metaEnd + 6

	greeting := firstNonEmpty(inv.Greeting, "Sehr geehrte Damen und Herren,")
	intro := firstNonEmpty(seller.IntroText, "wir erlauben uns, Ihnen folgende Posten in Rechnung zu stellen.")
	setPDFFont(pdf, "", 10)
	pdf.SetXY(marginL, y)
	pdf.MultiCell(contentW, 5, greeting+"\n\n"+intro, "", "L", false)
	y = pdf.GetY() + 6

	// Line items table
	headers := []string{"Pos.", "Beschreibung", "Menge", "Einheit", "USt.", "Einzelpreis", "Gesamt"}
	widths := []float64{10, 58, 17, 17, 14, 27, 27}
	drawTableHeader := func() {
		setPDFFont(pdf, "B", 8)
		pdf.SetFillColor(245, 245, 245)
		pdf.SetXY(marginL, pdf.GetY())
		for i, h := range headers {
			align := "LM"
			if i >= 2 {
				align = "RM"
			}
			pdf.CellFormat(widths[i], 6, h, "B", 0, align, true, 0, "")
		}
		pdf.Ln(6)
	}
	pdf.SetY(y)
	drawTableHeader()

	const lineH = 4.2
	for i, l := range inv.Lines {
		qty, _ := parseDec(l.Quantity)
		price, _ := parseDec(l.UnitPrice)
		disc, _ := parseDec(l.DiscountPct)
		net := qty.Mul(price)
		if disc.IsPositive() {
			net = net.Sub(net.Mul(disc).Div(decimal.NewFromInt(100)))
		}
		net = net.Round(2)
		desc := l.Description
		vals := []string{
			fmt.Sprintf("%d.", i+1),
			desc,
			qty.StringFixed(2),
			unitDisplay(l.Unit),
			fmtTaxRate(l.TaxRate) + "%",
			fmtMoney(decStr(price), inv.Currency),
			fmtMoney(decStr(net), inv.Currency),
		}
		setPDFFont(pdf, "", 9)
		descLines := pdf.SplitLines([]byte(desc), widths[1]-2)
		n := len(descLines)
		if n < 1 {
			n = 1
		}
		rowH := float64(n)*lineH + 3
		if rowH < 8 {
			rowH = 8
		}
		startY := pdf.GetY()
		if startY+rowH > 250 {
			pdf.AddPage()
			drawWatermark()
			pdf.SetY(marginT + 6)
			drawTableHeader()
			startY = pdf.GetY()
		}
		x0 := marginL
		pdf.SetXY(x0, startY)
		pdf.CellFormat(widths[0], rowH, vals[0], "", 0, "LM", false, 0, "")
		// Description: vertically centred inside the row.
		descH := float64(n) * lineH
		pdf.SetXY(x0+widths[0], startY+(rowH-descH)/2)
		pdf.MultiCell(widths[1], lineH, desc, "", "L", false)
		pdf.SetXY(x0+widths[0]+widths[1], startY)
		for j := 2; j < len(vals); j++ {
			pdf.CellFormat(widths[j], rowH, vals[j], "", 0, "RM", false, 0, "")
		}
		pdf.SetY(startY + rowH)
		pdf.SetDrawColor(220, 220, 220)
		pdf.Line(marginL, pdf.GetY(), marginL+contentW, pdf.GetY())
		pdf.SetDrawColor(0, 0, 0)
	}

	// Totals
	if pdf.GetY() > 225 {
		pdf.AddPage()
		drawWatermark()
		pdf.SetY(marginT + 6)
	}
	pdf.SetY(pdf.GetY() + 6)
	setPDFFont(pdf, "", 10)
	const labelW, valueW = 45.0, 30.0
	labelX := marginL + contentW - labelW - valueW
	pdf.SetX(labelX)
	pdf.Cell(labelW, 6, "Netto")
	pdf.CellFormat(valueW, 6, fmtMoney(inv.Totals.Net, inv.Currency), "", 0, "R", false, 0, "")
	pdf.Ln(6)
	for _, b := range inv.Totals.TaxBuckets {
		pdf.SetX(labelX)
		pdf.Cell(labelW, 6, "zzgl. "+fmtTaxRate(b.TaxRate)+"% USt.")
		pdf.CellFormat(valueW, 6, fmtMoney(b.Tax, inv.Currency), "", 0, "R", false, 0, "")
		pdf.Ln(6)
	}
	setPDFFont(pdf, "B", 11)
	pdf.SetX(labelX)
	pdf.Cell(labelW, 7, "Gesamt")
	pdf.CellFormat(valueW, 7, fmtMoney(inv.Totals.Gross, inv.Currency), "", 0, "R", false, 0, "")
	pdf.Ln(12)

	pay := firstNonEmpty(seller.PaymentText, "Bitte überweisen Sie den Rechnungsbetrag innerhalb der nächsten 30 Tage auf das unten genannte Konto.")
	if inv.Note != "" {
		pay = inv.Note + "\n\n" + pay
	}
	setPDFFont(pdf, "", 9)
	pdf.SetX(marginL)
	pdf.MultiCell(contentW, 4.5, pay, "", "L", false)
	pdf.Ln(4)

	// Signature image + closing name
	pdf.SetAutoPageBreak(false, 0)
	sigY := pdf.GetY()
	if abs, ok := resolveAsset(watchRoot, seller.SignatureRelPath); ok && sigY < 235 {
		if h, err := placeImage(pdf, abs, marginL, sigY, 45, 18); err == nil {
			pdf.SetXY(marginL, sigY+h+2)
		}
	}
	closing := firstNonEmpty(seller.ClosingName, seller.ContactName, seller.ManagingDirector)
	if closing != "" {
		setPDFFont(pdf, "", 10)
		pdf.SetX(marginL)
		pdf.Cell(0, 5, closing)
	}

	// Footer (Papierkram-style, three columns)
	footerY := 268.0
	pdf.SetDrawColor(200, 200, 200)
	pdf.Line(marginL, footerY-3, marginL+contentW, footerY-3)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetTextColor(80, 80, 80)
	colW := contentW / 3
	left := filterEmpty([]string{
		seller.Name, seller.Street, strings.TrimSpace(seller.PostalCode + " " + seller.City),
		prefix("USt-ID: ", seller.VATID),
		prefix("Geschäftsführer: ", seller.ManagingDirector),
		prefix("Handelsregisternr.: ", seller.RegisterNumber),
	})
	mid := filterEmpty([]string{
		"Kontakt",
		prefix("Telefon: ", seller.Phone),
		prefix("E-Mail: ", seller.Email),
		prefix("Website: ", seller.Website),
	})
	right := filterEmpty([]string{
		"Bankverbindung",
		prefix("Bank: ", seller.BankName),
		prefix("IBAN: ", seller.IBAN),
		prefix("BIC: ", seller.BIC),
		prefix("Kontoinhaber: ", firstNonEmpty(seller.AccountHolder, seller.Name)),
	})
	writeFooterColumn(pdf, marginL, footerY, colW-2, left)
	writeFooterColumn(pdf, marginL+colW, footerY, colW-2, mid)
	writeFooterColumn(pdf, marginL+2*colW, footerY, colW, right)
	pdf.SetTextColor(0, 0, 0)

	if len(inv.TimeDetails) > 0 {
		renderTimeDetailsPage(pdf, inv, marginL, marginT, contentW, drawWatermark)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// renderTimeDetailsPage appends "Abgerechnete Zeiten".
// Grouped by Dienstleistung (header once), then times ascending; all columns left-aligned.
func renderTimeDetailsPage(pdf *gofpdf.Fpdf, inv Invoice, marginL, marginT, contentW float64, watermark func()) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		loc = time.Local
	}

	headers := []string{"Datum", "Aufgabe", "Uhrzeit", "Dauer"}
	widths := []float64{26, 0, 32, 18}
	widths[1] = contentW - (widths[0] + widths[2] + widths[3])
	const lineH = 4.2
	const align = "L"

	details := append([]TimeDetail(nil), inv.TimeDetails...)
	sort.SliceStable(details, func(i, j int) bool {
		si, sj := details[i].ServiceName, details[j].ServiceName
		if si != sj {
			return si < sj
		}
		// Prefer stable service id when names match.
		if details[i].ServiceArticleID != details[j].ServiceArticleID {
			return details[i].ServiceArticleID < details[j].ServiceArticleID
		}
		return details[i].StartedAt.Before(details[j].StartedAt)
	})

	pdf.SetAutoPageBreak(false, 0)
	writeColumnHeader := func() {
		setPDFFont(pdf, "B", 8)
		pdf.SetFillColor(245, 245, 245)
		pdf.SetX(marginL)
		for i, h := range headers {
			pdf.CellFormat(widths[i], 6, h, "B", 0, align, true, 0, "")
		}
		pdf.Ln(6)
		pdf.Ln(3.5) // space before first service group
	}
	newPage := func() {
		pdf.AddPage()
		watermark()
		pdf.SetXY(marginL, marginT)
		setPDFFont(pdf, "B", 14)
		pdf.CellFormat(contentW, 8, "Abgerechnete Zeiten", "", 0, align, false, 0, "")
		pdf.Ln(9)
		setPDFFont(pdf, "", 8)
		pdf.SetTextColor(90, 90, 90)
		pdf.SetX(marginL)
		pdf.CellFormat(contentW, 4, "Rechnung "+firstNonEmpty(inv.Number, "–"), "", 0, align, false, 0, "")
		pdf.SetTextColor(0, 0, 0)
		pdf.Ln(8)
		writeColumnHeader()
	}
	newPage()

	writeServiceHeader := func(name string, withTopGap bool) {
		if withTopGap {
			pdf.Ln(3.5)
		}
		setPDFFont(pdf, "B", 7.5)
		pdf.SetFillColor(232, 232, 232)
		pdf.SetTextColor(95, 95, 95)
		pdf.SetX(marginL)
		pdf.MultiCell(contentW, 4, name, "0", align, true)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFillColor(255, 255, 255)
		pdf.Ln(2.2)
		setPDFFont(pdf, "", 8.5)
	}

	totalMin := 0
	lastSvcKey := "\x00" // force first header
	for _, d := range details {
		start := d.StartedAt.In(loc)
		stop := d.StoppedAt.In(loc)
		mins := d.Minutes
		if mins <= 0 && !d.StoppedAt.IsZero() && d.StoppedAt.After(d.StartedAt) {
			mins = int(d.StoppedAt.Sub(d.StartedAt).Round(time.Minute) / time.Minute)
		}
		totalMin += mins

		svc := strings.TrimSpace(d.ServiceName)
		if svc == "" {
			svc = "—"
		}
		svcKey := firstNonEmpty(d.ServiceArticleID, svc)

		span := start.Format("15:04")
		if !d.StoppedAt.IsZero() {
			span += " – " + stop.Format("15:04")
		}
		title := strings.TrimSpace(d.Title)
		if title == "" {
			title = strings.TrimSpace(d.ServiceName)
		}
		if title == "" {
			title = "—"
		}
		notes := strings.TrimSpace(d.Notes)
		titleBlock := title
		if notes != "" {
			titleBlock += "\n" + notes
		}
		vals := []string{
			start.Format("02.01.2006"),
			titleBlock,
			span,
			fmtHM(mins),
		}

		setPDFFont(pdf, "", 8.5)
		maxLines := 1
		cellLines := make([][]string, len(vals))
		for i, v := range vals {
			var ls []string
			for _, part := range strings.Split(v, "\n") {
				for _, b := range pdf.SplitLines([]byte(part), widths[i]-2) {
					ls = append(ls, string(b))
				}
			}
			if len(ls) == 0 {
				ls = []string{""}
			}
			cellLines[i] = ls
			if len(ls) > maxLines {
				maxLines = len(ls)
			}
		}
		rowH := float64(maxLines)*lineH + 3
		if rowH < 8 {
			rowH = 8
		}

		needSvc := 0.0
		if svcKey != lastSvcKey {
			needSvc = 14
		}
		if pdf.GetY()+needSvc+rowH+2 > 270 {
			newPage()
			setPDFFont(pdf, "", 8.5)
			// Re-print service header after page break when continuing same group.
			if svcKey == lastSvcKey {
				writeServiceHeader(svc, false)
			}
		}
		if svcKey != lastSvcKey {
			writeServiceHeader(svc, lastSvcKey != "\x00")
			lastSvcKey = svcKey
		}

		startY := pdf.GetY()
		x := marginL
		for i, ls := range cellLines {
			h := float64(len(ls)) * lineH
			yy := startY + (rowH-h)/2
			for _, ln := range ls {
				pdf.SetXY(x, yy)
				pdf.CellFormat(widths[i], lineH, ln, "", 0, align, false, 0, "")
				yy += lineH
			}
			x += widths[i]
		}
		pdf.SetY(startY + rowH)
		pdf.SetDrawColor(220, 220, 220)
		pdf.Line(marginL, pdf.GetY()+1, marginL+contentW, pdf.GetY()+1)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetY(pdf.GetY() + 2)
	}

	if pdf.GetY()+12 > 275 {
		newPage()
	}
	pdf.SetY(pdf.GetY() + 3)
	setPDFFont(pdf, "B", 9.5)
	pdf.SetX(marginL)
	labelW := widths[0] + widths[1] + widths[2]
	pdf.CellFormat(labelW, 7, "Summe", "", 0, align, false, 0, "")
	pdf.CellFormat(widths[3], 7, fmtHM(totalMin), "", 0, align, false, 0, "")
}

func resolveAsset(watchRoot, rel string) (string, bool) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", false
	}
	var abs string
	if filepath.IsAbs(rel) {
		abs = rel
	} else {
		abs = filepath.Join(watchRoot, rel)
	}
	if st, err := os.Stat(abs); err != nil || st.IsDir() {
		return "", false
	}
	return abs, true
}

// placeImage draws an image scaled to maxW/maxH (mm), returns drawn height.
func placeImage(pdf *gofpdf.Fpdf, absPath string, x, y, maxW, maxH float64) (float64, error) {
	ext := strings.ToLower(filepath.Ext(absPath))
	imgType := ""
	switch ext {
	case ".png":
		imgType = "PNG"
	case ".jpg", ".jpeg":
		imgType = "JPG"
	case ".gif":
		imgType = "GIF"
	default:
		return 0, fmt.Errorf("unsupported image type %s", ext)
	}
	opt := gofpdf.ImageOptions{ImageType: imgType, ReadDpi: true}
	info := pdf.RegisterImageOptions(absPath, opt)
	if info == nil {
		return 0, fmt.Errorf("register image %s", absPath)
	}
	w, h := info.Extent()
	if w <= 0 || h <= 0 {
		return 0, fmt.Errorf("invalid image size")
	}
	// Extent is in the current unit (mm).
	scale := 1.0
	if w > maxW {
		scale = maxW / w
	}
	if h*scale > maxH {
		scale = maxH / h
	}
	dw, dh := w*scale, h*scale
	pdf.ImageOptions(absPath, x, y, dw, dh, false, opt, 0, "")
	return dh, nil
}
