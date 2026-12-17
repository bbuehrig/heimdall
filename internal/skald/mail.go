package skald

import (
	"encoding/base64"
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

// SendEmail attaches PDF (and XML if present) via SMTP when configured.
func (s *Service) SendEmail(id, to string) error {
	if !s.SMTPConfigured() {
		return fmt.Errorf("%w: SMTP not configured — download PDF/XML instead", ErrNotConfigured)
	}
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return err
	}
	if inv.Artifacts.PDF == "" {
		return fmt.Errorf("%w: approve invoice before sending", ErrValidation)
	}
	if strings.TrimSpace(to) == "" {
		if inv.CustomerSnap != nil {
			to = inv.CustomerSnap.Email
		}
	}
	if strings.TrimSpace(to) == "" {
		return fmt.Errorf("%w: recipient email required", ErrValidation)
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

	subject := fmt.Sprintf("Rechnung %s", firstNonEmpty(inv.Number, inv.ID))
	body := fmt.Sprintf("Im Anhang finden Sie Rechnung %s (PDF/A ZUGFeRD).", inv.Number)
	msg := buildMIME(s.cfg.SMTP.From, to, subject, body, invoiceArtifactBaseName(inv), pdfBytes, xmlBytes)

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTP.Host, s.cfg.SMTP.Port)
	var auth smtp.Auth
	if s.cfg.SMTP.User != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTP.User, s.cfg.SMTP.Password, s.cfg.SMTP.Host)
	}
	if err := smtp.SendMail(addr, auth, s.cfg.SMTP.From, []string{to}, msg); err != nil {
		return err
	}
	if inv.Status == StatusApproved {
		_, _ = s.SetStatus(id, StatusSent)
	}
	return nil
}

func buildMIME(from, to, subject, body, number string, pdf, xml []byte) []byte {
	boundary := "heimdall-skald-boundary"
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + subject + "\r\n")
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
