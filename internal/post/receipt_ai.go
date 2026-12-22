package post

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"heimdall/internal/extract"
)

const mailReceiptPrompt = `Decide whether this e-mail itself delivers a receipt or invoice.
Return one JSON object only:
{"receipt":true,"reason":"short reason","confidence":0.0}

Yes:
- Monatsrechnung, Rechnung, Invoice, Stornorechnung, or Endabrechnung with the bill itself
- Zahlungsbeleg, PayPal receipt, or other payment receipt
- forwarded mail with the invoice PDF

No:
- Re: Rechnung or a question about an invoice
- Prozessänderung, reminder, or notice about future e-invoicing
- Haltererklärung, contract, profile, privacy notice, or job inquiry
- missing-receipt list from a tax advisor

If the mail contains the invoice or payment receipt, receipt=true.
If it only talks about an invoice, receipt=false.
If unsure, receipt=false.
Fill receipt, reason, and confidence from this mail. Do not copy the schema text.`

func (s *Service) receiptByAI(msg Message) (bool, bool) {
	s.mu.Lock()
	analyze := s.analyze
	s.mu.Unlock()
	if analyze == nil {
		return false, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	raw, err := analyze(ctx, mailReceiptPrompt, receiptAIBody(s, msg))
	if err != nil {
		s.log.Warn("mail receipt ai failed", "err", err)
		return false, false
	}
	var parsed struct {
		Receipt    *bool   `json:"receipt"`
		Class      string  `json:"class"`
		Reason     string  `json:"reason"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &parsed); err != nil {
		s.log.Warn("mail receipt ai parse failed", "err", err)
		return false, false
	}
	receipt := false
	switch {
	case parsed.Receipt != nil:
		receipt = *parsed.Receipt
	case strings.EqualFold(parsed.Class, ClassReceipt):
		receipt = true
	default:
		return false, false
	}
	if receipt && parsed.Confidence > 0 && parsed.Confidence < 0.55 {
		receipt = false
	}
	s.log.Info("mail receipt ai", "subject", msg.Subject, "receipt", receipt, "reason", parsed.Reason)
	return receipt, true
}

func receiptAIBody(s *Service, msg Message) string {
	var b strings.Builder
	b.WriteString("From: " + msg.From + "\n")
	b.WriteString("Email: " + msg.FromEmail + "\n")
	b.WriteString("Subject: " + msg.Subject + "\n")
	if len(msg.Attachments) > 0 {
		b.WriteString("Attachments:")
		for _, att := range msg.Attachments {
			if att.Filename != "" {
				b.WriteString(" " + att.Filename)
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + receiptMailText(msg) + "\n")
	if text := attachmentTextForAI(msg); text != "" {
		b.WriteString("\nAttachment text:\n" + text + "\n")
	}
	if s != nil {
		if examples := s.loadReceiptTraining(); len(examples) > 0 {
			b.WriteString("\nEarlier yes/no decisions:\n")
			start := 0
			if len(examples) > 8 {
				start = len(examples) - 8
			}
			for _, ex := range examples[start:] {
				label := "no"
				if ex.Receipt {
					label = "yes"
				}
				fmt.Fprintf(&b, "- %s | %s | %s | %s\n", ex.FromEmail, label, ex.Subject, strings.Join(ex.Filenames, ", "))
			}
		}
	}
	return b.String()
}

func receiptMailText(msg Message) string {
	clean := msg
	clean.Text = stripStyleBlocks(msg.Text)
	return mailTextForLLM(clean)
}

var styleBlockRE = regexp.MustCompile(`(?is)<(style|script)\b[^>]*>.*?</(style|script)>`)

func stripStyleBlocks(s string) string {
	return styleBlockRE.ReplaceAllString(s, " ")
}

func attachmentTextForAI(msg Message) string {
	var parts []string
	for _, att := range msg.Attachments {
		if !isDocumentAttachment(att) || len(att.Data) == 0 {
			continue
		}
		if strings.ToLower(path.Ext(att.Filename)) != ".pdf" {
			continue
		}
		text := pdfAttachmentText(att)
		if text == "" {
			continue
		}
		if len(text) > 1800 {
			text = text[:1800]
		}
		parts = append(parts, att.Filename+":\n"+text)
		if len(parts) == 2 {
			break
		}
	}
	return strings.Join(parts, "\n\n")
}

func pdfAttachmentText(att Attachment) string {
	f, err := os.CreateTemp("", "heimdall-mail-*.pdf")
	if err != nil {
		return ""
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(att.Data); err != nil {
		_ = f.Close()
		return ""
	}
	if err := f.Close(); err != nil {
		return ""
	}
	_, text, err := extract.FileText(name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(text)
}
