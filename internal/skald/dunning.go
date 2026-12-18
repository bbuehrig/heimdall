package skald

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/shopspring/decimal"

	"heimdall/internal/osopen"
)

// DunningFollowUpDays is the new payment deadline printed on a dunning letter.
const DunningFollowUpDays = 7

var dunningStages = []string{DunningReminder, DunningFirst, DunningSecond}

// InvoiceDueDate is the due date used for overdue checks.
// Frozen invoices without a due date fall back to the issue date (same as the PDF).
func InvoiceDueDate(inv Invoice) string {
	if d := strings.TrimSpace(inv.DueDate); d != "" {
		return d
	}
	return strings.TrimSpace(inv.IssueDate)
}

// InvoiceOpenAmount is gross minus recorded payments, never negative.
func InvoiceOpenAmount(inv Invoice) (decimal.Decimal, error) {
	gross, err := parseDec(inv.Totals.Gross)
	if err != nil {
		return decimal.Zero, err
	}
	paid, err := parseDec(inv.PaidAmount)
	if err != nil {
		return decimal.Zero, err
	}
	open := gross.Sub(paid)
	if open.IsNegative() {
		return decimal.Zero, nil
	}
	return open, nil
}

// InvoiceIsOverdue is true after the due day has ended, for approved/sent
// invoices with an open amount. Drafts, paid, cancelled, and storno documents
// are never overdue.
func InvoiceIsOverdue(inv Invoice, now time.Time) bool {
	switch inv.Status {
	case StatusDraft, StatusPaid, StatusCancelled:
		return false
	}
	if isStornoNumber(inv.Number) || strings.TrimSpace(inv.CreditOf) != "" {
		return false
	}
	open, err := InvoiceOpenAmount(inv)
	if err != nil || !open.IsPositive() {
		return false
	}
	due := InvoiceDueDate(inv)
	t, err := time.ParseInLocation("2006-01-02", due, now.Location())
	if err != nil {
		return false
	}
	end := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, now.Location())
	return now.After(end)
}

func normalizeDunningStage(stage string) string {
	switch strings.ToLower(strings.TrimSpace(stage)) {
	case DunningReminder, "zahlungserinnerung", "erinnerung":
		return DunningReminder
	case DunningFirst, "1", "mahnung1", "1. mahnung":
		return DunningFirst
	case DunningSecond, "2", "mahnung2", "2. mahnung":
		return DunningSecond
	default:
		return ""
	}
}

func dunningStageTitle(stage string) string {
	switch stage {
	case DunningReminder:
		return "Zahlungserinnerung"
	case DunningFirst:
		return "1. Mahnung"
	case DunningSecond:
		return "2. Mahnung"
	default:
		return "Mahnung"
	}
}

func dunningFilePrefix(stage string) string {
	switch stage {
	case DunningReminder:
		return "Zahlungserinnerung"
	case DunningFirst:
		return "1_Mahnung"
	case DunningSecond:
		return "2_Mahnung"
	default:
		return "Mahnung"
	}
}

func hasDunningStage(inv Invoice, stage string) bool {
	for _, n := range inv.Dunning {
		if n.Stage == stage {
			return true
		}
	}
	return false
}

func nextDunningStage(inv Invoice) string {
	for _, stage := range dunningStages {
		if !hasDunningStage(inv, stage) {
			return stage
		}
	}
	return ""
}

func findDunningNotice(inv Invoice, stage string) (DunningNotice, bool) {
	for _, n := range inv.Dunning {
		if n.Stage == stage {
			return n, true
		}
	}
	return DunningNotice{}, false
}

func (s *Service) invoiceParties(inv Invoice) (Invoice, error) {
	if inv.SellerSnap == nil {
		seller, err := s.store.GetSeller()
		if err != nil {
			return Invoice{}, err
		}
		sc := seller
		inv.SellerSnap = &sc
	}
	if inv.CustomerSnap == nil {
		customer, err := s.store.GetCustomer(inv.CustomerID)
		if err != nil {
			return Invoice{}, err
		}
		cc := customer
		inv.CustomerSnap = &cc
	}
	if strings.TrimSpace(inv.Totals.Gross) == "" && len(inv.Lines) > 0 {
		tot, err := ComputeTotals(inv.Lines)
		if err != nil {
			return Invoice{}, err
		}
		inv.Totals = tot
	}
	return inv, nil
}

func dunningArtifactBaseName(inv Invoice, stage, issueDate string) string {
	num := sanitizeFileName(firstNonEmpty(inv.Number, inv.ID))
	recipient := "Empfaenger"
	if inv.CustomerSnap != nil && strings.TrimSpace(inv.CustomerSnap.Name) != "" {
		recipient = sanitizeFileName(inv.CustomerSnap.Name)
	}
	date := strings.TrimSpace(issueDate)
	if len(date) != 10 {
		date = time.Now().Format("2006-01-02")
	}
	return sanitizeFileName(fmt.Sprintf("%s_%s_%s_%s", dunningFilePrefix(stage), num, recipient, date))
}

func dunningDocumentTitle(inv Invoice, stage, issueDate string) string {
	parts := []string{dunningStageTitle(stage)}
	if n := strings.TrimSpace(inv.Number); n != "" {
		parts = append(parts, n)
	}
	if inv.CustomerSnap != nil {
		if c := strings.TrimSpace(inv.CustomerSnap.Name); c != "" {
			parts = append(parts, c)
		}
	}
	if d := strings.TrimSpace(issueDate); d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}

func dunningLetterBody(stage, invoiceNumber, invoiceDue, followUpDue, openAmount, currency string) string {
	open := fmtMoney(openAmount, currency)
	switch stage {
	case DunningReminder:
		return strings.Join([]string{
			"bei der Durchsicht unserer Unterlagen haben wir festgestellt, dass die nachstehende Rechnung noch nicht vollständig beglichen ist.",
			"Das Zahlungsziel vom " + fmtDEDate(invoiceDue) + " ist überschritten.",
			"",
			"Sollten Sie die Zahlung bereits veranlasst haben, betrachten Sie dieses Schreiben bitte als gegenstandslos.",
			"Wir bitten Sie, den offenen Betrag von " + open + " bis zum " + fmtDEDate(followUpDue) + " auf das unten genannte Konto zu überweisen.",
		}, "\n")
	case DunningFirst:
		return strings.Join([]string{
			"trotz Fälligkeit am " + fmtDEDate(invoiceDue) + " ist die Rechnung " + invoiceNumber + " noch offen.",
			"",
			"Wir fordern Sie auf, den offenen Betrag von " + open + " bis zum " + fmtDEDate(followUpDue) + " auf das unten genannte Konto zu überweisen.",
			"Sollte die Zahlung bereits erfolgt sein, betrachten Sie diese Mahnung bitte als gegenstandslos.",
		}, "\n")
	default:
		return strings.Join([]string{
			"die Rechnung " + invoiceNumber + " ist weiterhin unbezahlt. Dies ist unsere zweite Mahnung.",
			"",
			"Bitte überweisen Sie den offenen Betrag von " + open + " bis zum " + fmtDEDate(followUpDue) + " auf das unten genannte Konto.",
			"Sollte die Zahlung bereits erfolgt sein, betrachten Sie diese Mahnung bitte als gegenstandslos.",
		}, "\n")
	}
}

// CreateDunning writes the next (or requested) dunning PDF for an overdue invoice.
// Sequence is Zahlungserinnerung → 1. Mahnung → 2. Mahnung. Frozen invoice PDFs stay unchanged.
func (s *Service) CreateDunning(id, stage string) (Invoice, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return Invoice{}, err
	}
	want := normalizeDunningStage(stage)
	if strings.TrimSpace(stage) != "" && want == "" {
		return Invoice{}, fmt.Errorf("%w: unknown dunning stage", ErrValidation)
	}
	next := nextDunningStage(inv)
	if next == "" {
		return Invoice{}, fmt.Errorf("%w: all dunning stages already issued", ErrValidation)
	}
	if want == "" {
		want = next
	}
	if hasDunningStage(inv, want) {
		return Invoice{}, fmt.Errorf("%w: %s already issued", ErrValidation, dunningStageTitle(want))
	}
	if want != next {
		return Invoice{}, fmt.Errorf("%w: create %s first", ErrValidation, dunningStageTitle(next))
	}

	now := time.Now()
	if !InvoiceIsOverdue(inv, now) {
		return Invoice{}, fmt.Errorf("%w: dunning only for overdue invoices with an open amount", ErrValidation)
	}

	letterInv, err := s.invoiceParties(inv)
	if err != nil {
		return Invoice{}, err
	}
	if letterInv.SellerSnap == nil || letterInv.CustomerSnap == nil {
		return Invoice{}, fmt.Errorf("%w: missing snapshots", ErrValidation)
	}

	issueDate := now.Format("2006-01-02")
	followUp := now.AddDate(0, 0, DunningFollowUpDays).Format("2006-01-02")
	year := parseYear(issueDate, now.Year())
	relDir := filepath.Join(s.EffectiveOutputDir(), fmt.Sprintf("%04d", year))
	absDir := filepath.Join(s.watchRoot, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return Invoice{}, err
	}
	base := dunningArtifactBaseName(letterInv, want, issueDate)
	pdfRel := filepath.ToSlash(filepath.Join(relDir, base+".pdf"))
	pdfAbs := filepath.Join(s.watchRoot, filepath.FromSlash(pdfRel))

	notice := DunningNotice{
		Stage:     want,
		PDF:       pdfRel,
		IssueDate: issueDate,
		DueDate:   followUp,
		CreatedAt: now.UTC(),
	}
	pdfBytes, err := renderDunningPDF(letterInv, notice, s.watchRoot)
	if err != nil {
		return Invoice{}, fmt.Errorf("dunning pdf: %w", err)
	}
	if err := writeFrozenFile(pdfAbs, pdfBytes); err != nil {
		return Invoice{}, err
	}

	inv.Dunning = append(inv.Dunning, notice)
	inv.ReminderDate = issueDate
	inv.Immutable = true
	inv.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	s.log.Info("skald dunning issued", "id", inv.ID, "number", inv.Number, "stage", want, "pdf", pdfRel)
	return inv, nil
}

// OpenDunningPDF returns the on-disk path of an issued dunning letter.
func (s *Service) OpenDunningPDF(id, stage string) (string, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return "", err
	}
	want := normalizeDunningStage(stage)
	if want == "" {
		return "", fmt.Errorf("%w: unknown dunning stage", ErrValidation)
	}
	notice, ok := findDunningNotice(inv, want)
	if !ok || strings.TrimSpace(notice.PDF) == "" {
		return "", ErrNotFound
	}
	abs := s.ArtifactAbsPath(notice.PDF)
	if _, err := os.Stat(abs); err != nil {
		return "", ErrNotFound
	}
	return abs, nil
}

// RevealDunningPDF opens an issued dunning PDF in the host file manager.
func (s *Service) RevealDunningPDF(id, stage string) (string, error) {
	path, err := s.OpenDunningPDF(id, stage)
	if err != nil {
		return "", err
	}
	if err := osopen.RevealOrOpenDir(path); err != nil {
		return "", err
	}
	return path, nil
}

func renderDunningPDF(inv Invoice, notice DunningNotice, watchRoot string) ([]byte, error) {
	seller := inv.SellerSnap
	buyer := inv.CustomerSnap
	if seller == nil || buyer == nil {
		return nil, fmt.Errorf("missing party snapshots")
	}

	open, err := InvoiceOpenAmount(inv)
	if err != nil {
		return nil, err
	}
	paid, err := parseDec(inv.PaidAmount)
	if err != nil {
		return nil, err
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	title := dunningDocumentTitle(inv, notice.Stage, notice.IssueDate)
	pdf.SetTitle(title, false)
	pdf.SetSubject(title, false)
	pdf.SetAuthor(seller.Name, false)
	pdf.SetCreator("Heimdall SKALD", false)
	if err := registerPDFFonts(pdf); err != nil {
		return nil, fmt.Errorf("fonts: %w", err)
	}

	const (
		marginL = 25.0
		marginR = 20.0
		marginT = 12.0
		pageW   = 210.0
	)
	contentW := pageW - marginL - marginR

	pdf.SetMargins(marginL, marginT, marginR)
	pdf.SetAutoPageBreak(true, 36)
	pdf.AddPage()
	drawFoldMarks(pdf)

	if seller.ShowLogo || strings.TrimSpace(seller.LogoRelPath) != "" {
		if abs, ok := resolveAsset(watchRoot, seller.LogoRelPath); ok {
			_, _ = placeImage(pdf, abs, marginL, marginT, 55, 26)
		}
	}

	setPDFFont(pdf, "B", 16)
	pdf.SetXY(marginL, marginT)
	pdf.CellFormat(contentW, 8, dunningStageTitle(notice.Stage), "", 0, "R", false, 0, "")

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

	metaY := 98.5
	cols := []struct {
		label string
		val   string
		w     float64
	}{
		{"Rechnung", firstNonEmpty(inv.Number, "–"), 40},
		{"Rechnungsdatum", fmtDEDate(inv.IssueDate), 35},
		{"Ursprünglich fällig", fmtDEDate(InvoiceDueDate(inv)), 40},
		{"Datum", fmtDEDate(notice.IssueDate), 25},
		{"Kundennummer", firstNonEmpty(buyer.Number, "–"), 25},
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
	y := metaEnd + 8

	greeting := firstNonEmpty(inv.Greeting, "Sehr geehrte Damen und Herren,")
	body := dunningLetterBody(notice.Stage, firstNonEmpty(inv.Number, "–"), InvoiceDueDate(inv), notice.DueDate, decStr(open), inv.Currency)
	setPDFFont(pdf, "", 10)
	pdf.SetXY(marginL, y)
	pdf.MultiCell(contentW, 5, greeting+"\n\n"+body, "", "L", false)
	y = pdf.GetY() + 8

	rows := [][2]string{
		{"Rechnungsbetrag", fmtMoney(inv.Totals.Gross, inv.Currency)},
		{"Bereits bezahlt", fmtMoney(decStr(paid), inv.Currency)},
		{"Offener Betrag", fmtMoney(decStr(open), inv.Currency)},
		{"Zahlbar bis", fmtDEDate(notice.DueDate)},
	}
	setPDFFont(pdf, "", 10)
	labelX := marginL
	valueX := marginL + 55
	for i, row := range rows {
		style := ""
		if i == 2 {
			style = "B"
		}
		setPDFFont(pdf, style, 10)
		pdf.SetXY(labelX, y)
		pdf.Cell(55, 6, row[0])
		pdf.SetXY(valueX, y)
		pdf.Cell(50, 6, row[1])
		y += 6
	}

	y += 8
	setPDFFont(pdf, "", 9)
	pdf.SetXY(marginL, y)
	pay := "Bitte überweisen Sie den offenen Betrag unter Angabe der Rechnungsnummer " + firstNonEmpty(inv.Number, "–") + "."
	if iban := strings.TrimSpace(seller.IBAN); iban != "" {
		pay += "\nIBAN: " + iban
		if bic := strings.TrimSpace(seller.BIC); bic != "" {
			pay += "  BIC: " + bic
		}
	}
	pdf.MultiCell(contentW, 4.5, pay, "", "L", false)

	pdf.SetAutoPageBreak(false, 0)
	sigY := pdf.GetY() + 8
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

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
