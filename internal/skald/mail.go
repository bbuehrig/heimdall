package skald

import (
	"encoding/base64"
	"fmt"
	"net/smtp"
	"os"
	"strings"
	"time"
	"unicode"
)

const (
	defaultInvoiceMailSubject = "Rechnung {{invoice_number}}"
	defaultInvoiceMailBody    = "Guten Tag,\n\nanbei finden Sie die Rechnung {{invoice_number}} für {{period}}.\n\nRechnungsdatum: {{issue_date}}\nFällig am: {{due_date}}\nBetrag: {{gross}} {{currency}}\n\nMit freundlichen Grüßen\n{{seller_name}}\n"
)

// MailAttachment is one file shown in the compose dialog and attached on send.
type MailAttachment struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// MailCompose is the editable invoice e-mail before sending.
type MailCompose struct {
	To             string           `json:"to"`
	Subject        string           `json:"subject"`
	Body           string           `json:"body"`
	Attachments    []MailAttachment `json:"attachments"`
	SMTPConfigured bool             `json:"smtp_configured"`
}

// MailSend is the compose payload submitted from the UI.
type MailSend struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func boolPtr(v bool) *bool { return &v }

func invoiceAllowsEmail(inv Invoice) bool {
	if inv.Status == StatusDraft || inv.Status == StatusCancelled || inv.Artifacts.PDF == "" {
		return false
	}
	if inv.SendEmail != nil {
		return *inv.SendEmail
	}
	// Invoices frozen before the per-invoice flag existed remain sendable.
	return true
}

// ComposeInvoiceMail returns recipient, expanded template, and attachments.
func (s *Service) ComposeInvoiceMail(id string) (MailCompose, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return MailCompose{}, err
	}
	if !invoiceAllowsEmail(inv) {
		if inv.Status == StatusDraft || inv.Artifacts.PDF == "" {
			return MailCompose{}, fmt.Errorf("%w: approve invoice before sending", ErrValidation)
		}
		return MailCompose{}, fmt.Errorf("%w: invoice is not marked for e-mail", ErrValidation)
	}
	cust := s.invoiceMailCustomer(inv)
	vars := invoiceMailVars(inv, cust)
	subjectTpl := firstNonEmpty(strings.TrimSpace(cust.InvoiceMailSubject), defaultInvoiceMailSubject)
	bodyTpl := firstNonEmpty(strings.TrimSpace(cust.InvoiceMailBody), defaultInvoiceMailBody)
	base := invoiceArtifactBaseName(inv)
	out := MailCompose{
		To:             s.invoiceRecipientEmail(inv, ""),
		Subject:        expandMailTemplate(subjectTpl, vars),
		Body:           expandMailTemplate(bodyTpl, vars),
		SMTPConfigured: s.SMTPConfigured(),
		Attachments: []MailAttachment{
			{Kind: "pdf", Name: base + ".pdf"},
		},
	}
	if inv.Artifacts.XML != "" {
		out.Attachments = append(out.Attachments, MailAttachment{Kind: "xml", Name: base + ".xml"})
	}
	return out, nil
}

// SendEmail attaches PDF (and XML if present) via SMTP when configured.
func (s *Service) SendEmail(id string, msg MailSend) error {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return err
	}
	if inv.Status == StatusDraft || inv.Artifacts.PDF == "" {
		return fmt.Errorf("%w: approve invoice before sending", ErrValidation)
	}
	if !invoiceAllowsEmail(inv) {
		return fmt.Errorf("%w: invoice is not marked for e-mail", ErrValidation)
	}
	if !s.SMTPConfigured() {
		return fmt.Errorf("%w: SMTP not configured — download PDF/XML instead", ErrNotConfigured)
	}
	compose, err := s.ComposeInvoiceMail(id)
	if err != nil {
		return err
	}
	to := s.invoiceRecipientEmail(inv, msg.To)
	if to == "" {
		return fmt.Errorf("%w: recipient email required", ErrValidation)
	}
	if err := rejectMailHeader(to); err != nil {
		return err
	}
	subject := strings.TrimSpace(msg.Subject)
	if subject == "" {
		subject = compose.Subject
	}
	if err := rejectMailHeader(subject); err != nil {
		return err
	}
	body := msg.Body
	if strings.TrimSpace(body) == "" {
		body = compose.Body
	}

	pdfPath := s.ArtifactAbsPath(inv.Artifacts.PDF)
	pdfBytes, err := os.ReadFile(pdfPath)
	if err != nil {
		return err
	}
	var xmlBytes []byte
	if inv.Artifacts.XML != "" {
		xmlBytes, _ = os.ReadFile(s.ArtifactAbsPath(inv.Artifacts.XML))
	}

	smtpCfg := s.EffectiveSMTP()
	fromName, fromAddr := NormalizeSMTPIdentity(smtpCfg.From, smtpCfg.FromName, smtpCfg.User)
	if fromAddr == "" {
		return fmt.Errorf("%w: SMTP from must be an e-mail address", ErrValidation)
	}
	raw := buildMIME(FormatMailbox(fromName, fromAddr), to, subject, body, invoiceArtifactBaseName(inv), pdfBytes, xmlBytes)

	addr := fmt.Sprintf("%s:%d", smtpCfg.Host, smtpCfg.Port)
	var auth smtp.Auth
	if smtpCfg.User != "" {
		auth = smtp.PlainAuth("", smtpCfg.User, smtpCfg.Password, smtpCfg.Host)
	}
	if err := smtp.SendMail(addr, auth, fromAddr, []string{to}, raw); err != nil {
		return err
	}
	if inv.Status == StatusApproved {
		_, _ = s.SetStatus(id, StatusSent)
	}
	return nil
}

func (s *Service) invoiceMailCustomer(inv Invoice) Customer {
	if inv.CustomerSnap != nil {
		return *inv.CustomerSnap
	}
	if c, err := s.store.GetCustomer(inv.CustomerID); err == nil {
		return c
	}
	return Customer{}
}

func (s *Service) invoiceRecipientEmail(inv Invoice, to string) string {
	if e := strings.TrimSpace(to); e != "" {
		return e
	}
	cust := s.invoiceMailCustomer(inv)
	if e := strings.TrimSpace(cust.InvoiceEmail); e != "" {
		return e
	}
	if e := strings.TrimSpace(cust.ContactEmail); e != "" {
		return e
	}
	if e := strings.TrimSpace(cust.Email); e != "" {
		return e
	}
	if inv.CustomerSnap != nil {
		if c, err := s.store.GetCustomer(inv.CustomerID); err == nil {
			if e := strings.TrimSpace(c.InvoiceEmail); e != "" {
				return e
			}
			if e := strings.TrimSpace(c.ContactEmail); e != "" {
				return e
			}
			if e := strings.TrimSpace(c.Email); e != "" {
				return e
			}
		}
	}
	return ""
}

func invoiceMailVars(inv Invoice, cust Customer) map[string]string {
	sellerName := ""
	if inv.SellerSnap != nil {
		sellerName = strings.TrimSpace(inv.SellerSnap.Name)
	}
	due := firstNonEmpty(inv.DueDate, inv.IssueDate)
	return map[string]string{
		"customer_name":  strings.TrimSpace(cust.Name),
		"invoice_number": firstNonEmpty(inv.Number, inv.ID),
		"issue_date":     formatMailDate(inv.IssueDate),
		"due_date":       formatMailDate(due),
		"period":         invoiceMailPeriod(inv),
		"period_start":   formatMailDate(inv.PeriodStart),
		"period_end":     formatMailDate(inv.PeriodEnd),
		"gross":          formatMailMoney(inv.Totals.Gross),
		"net":            formatMailMoney(inv.Totals.Net),
		"currency":       firstNonEmpty(inv.Currency, "EUR"),
		"subject":        strings.TrimSpace(inv.Subject),
		"seller_name":    sellerName,
	}
}

func expandMailTemplate(tpl string, vars map[string]string) string {
	out := tpl
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v)
	}
	return out
}

func invoiceMailPeriod(inv Invoice) string {
	start, startOK := parseMailDate(inv.PeriodStart)
	end, endOK := parseMailDate(inv.PeriodEnd)
	switch {
	case startOK && endOK:
		if start.Year() == end.Year() && start.Month() == end.Month() {
			return germanMonth(start.Month()) + " " + start.Format("2006")
		}
		return formatMailDate(inv.PeriodStart) + " – " + formatMailDate(inv.PeriodEnd)
	case startOK:
		return germanMonth(start.Month()) + " " + start.Format("2006")
	case endOK:
		return germanMonth(end.Month()) + " " + end.Format("2006")
	}
	if issue, ok := parseMailDate(inv.IssueDate); ok {
		return germanMonth(issue.Month()) + " " + issue.Format("2006")
	}
	return ""
}

func parseMailDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func formatMailDate(s string) string {
	t, ok := parseMailDate(s)
	if !ok {
		return strings.TrimSpace(s)
	}
	return t.Format("02.01.2006")
}

func formatMailMoney(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "0,00"
	}
	return strings.ReplaceAll(s, ".", ",")
}

func germanMonth(m time.Month) string {
	names := [...]string{
		"", "Januar", "Februar", "März", "April", "Mai", "Juni",
		"Juli", "August", "September", "Oktober", "November", "Dezember",
	}
	if m < 1 || int(m) >= len(names) {
		return ""
	}
	return names[m]
}

func rejectMailHeader(v string) error {
	if strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%w: invalid mail header", ErrValidation)
	}
	return nil
}

func encodeMailHeader(v string) string {
	for _, r := range v {
		if r > unicode.MaxASCII {
			return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(v)) + "?="
		}
	}
	return v
}

// LooksLikeEmail reports a simple addr-spec with @ and a dot in the domain.
func LooksLikeEmail(s string) bool {
	s = strings.TrimSpace(s)
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 || strings.ContainsAny(s, " \t<>\"") {
		return false
	}
	return strings.Contains(s[at+1:], ".")
}

// ParseMailbox splits "Name <addr@host>" or a bare address.
func ParseMailbox(s string) (name, addr string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	if i := strings.LastIndex(s, "<"); i >= 0 && strings.HasSuffix(s, ">") {
		addr = strings.TrimSpace(s[i+1 : len(s)-1])
		name = strings.Trim(strings.TrimSpace(s[:i]), `"'`)
		if LooksLikeEmail(addr) {
			return name, addr
		}
		return "", ""
	}
	if LooksLikeEmail(s) {
		return "", s
	}
	return s, ""
}

// NormalizeSMTPIdentity returns display name and envelope address.
// A From value without @ is treated as display name when User is an e-mail.
func NormalizeSMTPIdentity(from, fromName, user string) (name, addr string) {
	parsedName, parsedAddr := ParseMailbox(from)
	name = strings.TrimSpace(fromName)
	if parsedAddr != "" {
		if name == "" {
			name = parsedName
		}
		return name, parsedAddr
	}
	if LooksLikeEmail(user) {
		if name == "" {
			name = parsedName
		}
		return name, strings.TrimSpace(user)
	}
	return name, ""
}

// FormatMailbox builds a From header value.
func FormatMailbox(name, addr string) string {
	addr = strings.TrimSpace(addr)
	name = strings.TrimSpace(name)
	if name == "" {
		return addr
	}
	return `"` + strings.ReplaceAll(encodeMailHeader(name), `"`, ``) + `" <` + addr + `>`
}

func buildMIME(from, to, subject, body, number string, pdf, xml []byte) []byte {
	boundary := "heimdall-skald-boundary"
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + encodeMailHeader(subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/mixed; boundary=" + boundary + "\r\n\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(body + "\r\n\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: application/pdf\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n")
	b.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s.pdf\"\r\n\r\n", number))
	b.WriteString(encodeBase64Lines(pdf))
	b.WriteString("\r\n")
	if len(xml) > 0 {
		b.WriteString("--" + boundary + "\r\n")
		b.WriteString("Content-Type: application/xml\r\n")
		b.WriteString("Content-Transfer-Encoding: base64\r\n")
		b.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s.xml\"\r\n\r\n", number))
		b.WriteString(encodeBase64Lines(xml))
		b.WriteString("\r\n")
	}
	b.WriteString("--" + boundary + "--\r\n")
	return []byte(b.String())
}

func encodeBase64Lines(data []byte) string {
	enc := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	for i := 0; i < len(enc); i += 76 {
		end := i + 76
		if end > len(enc) {
			end = len(enc)
		}
		b.WriteString(enc[i:end])
		b.WriteString("\r\n")
	}
	return b.String()
}
