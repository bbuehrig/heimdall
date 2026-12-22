package post

import (
	"path"
	"strings"
	"unicode"
)

var receiptWords = []string{
	"rechnung", "invoice", "beleg", "quittung", "receipt", "gutschrift",
	"credit note", "zahlungsbeleg", "honorarrechnung", "tax invoice", "endabrechnung",
}

var receiptBodyCues = []string{
	"anbei die rechnung", "anbei ihre rechnung", "anbei erhalten sie die rechnung",
	"im anhang die rechnung", "invoice attached", "attached invoice",
	"please find the invoice", "ihre rechnung", "payment receipt",
}

var decorativeNameParts = []string{
	"image0", "image1", "image2", "image3", "image4", "image5", "image6", "image7", "image8", "image9",
	"signatur", "signature", "logo", "facebook", "instagram", "linkedin", "twitter", "xing",
	"icon", "spacer", "pixel",
}

func (s *Service) isReceiptCandidate(msg Message) bool {
	if !mayContainReceipt(msg) || looksNonReceiptDocument(msg) {
		return false
	}
	if s != nil {
		if receipt, decided := s.receiptByAI(msg); decided {
			return receipt && receiptSupported(msg)
		}
	}
	return heuristicReceipt(msg, s)
}

func receiptSupported(msg Message) bool {
	if looksIntermediary(msg) && !receiptCueInSubjectOrFile(msg) {
		return false
	}
	if conversationalInvoice(msg) {
		return false
	}
	if hasInvoiceAttachment(msg) {
		return true
	}
	hay := strings.ToLower(msg.Subject + "\n" + receiptMailText(msg) + "\n" + attachmentTextForAI(msg))
	if matchReceiptWords(hay) || matchAny(hay, receiptBodyCues) {
		return true
	}
	return strings.Contains(hay, "€") || strings.Contains(hay, " eur")
}

func conversationalInvoice(msg Message) bool {
	sub := strings.ToLower(strings.TrimSpace(msg.Subject))
	if !(strings.HasPrefix(sub, "re:") || strings.HasPrefix(sub, "aw:") || strings.HasPrefix(sub, "wg:")) {
		return false
	}
	return !hasInvoiceAttachment(msg)
}

func hasInvoiceAttachment(msg Message) bool {
	for _, att := range msg.Attachments {
		if isDocumentAttachment(att) && matchReceiptWords(att.Filename) {
			return true
		}
	}
	return false
}

func heuristicReceipt(msg Message, s *Service) bool {
	clear := receiptCueInSubjectOrFile(msg)
	trainedReceipt, trainedOther := false, false
	if s != nil {
		trainedReceipt, trainedOther = s.matchReceiptTraining(msg)
	}
	if looksIntermediary(msg) && !clear {
		return false
	}
	if trainedOther && !clear {
		return false
	}
	if clear {
		return true
	}
	if trainedReceipt {
		return true
	}
	return matchAny(strings.ToLower(msg.Text), receiptBodyCues)
}

func looksNonReceiptDocument(msg Message) bool {
	hay := strings.ToLower(msg.Subject)
	for _, att := range msg.Attachments {
		hay += " " + strings.ToLower(att.Filename)
	}
	return matchAny(hay, []string{
		"haltererklärung", "haltererklaerung", "vertragsbestätigung", "vertragsbestaetigung",
		"datenschutzerklärung", "datenschutzerklaerung", "anfrage zur endabrechnung",
		"fehlende belege", "lohnbuchhaltung", "rundschreiben",
	})
}

func mayContainReceipt(msg Message) bool {
	if hasDocumentAttachment(msg) {
		return true
	}
	return matchReceiptWords(msg.Subject)
}

func hasDocumentAttachment(msg Message) bool {
	for _, att := range msg.Attachments {
		if isDocumentAttachment(att) {
			return true
		}
	}
	return false
}

func isDocumentAttachment(att Attachment) bool {
	if !isReceiptAttachment(att) {
		return false
	}
	return !isDecorativeAttachment(att)
}

func isDecorativeAttachment(att Attachment) bool {
	name := strings.ToLower(strings.TrimSpace(att.Filename))
	base := strings.TrimSuffix(name, path.Ext(name))
	base = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, base)
	for _, part := range decorativeNameParts {
		if strings.Contains(base, part) || strings.Contains(name, part) {
			return true
		}
	}
	return false
}

func receiptCueInSubjectOrFile(msg Message) bool {
	if matchReceiptWords(msg.Subject) {
		return true
	}
	for _, att := range msg.Attachments {
		if isDocumentAttachment(att) && matchReceiptWords(att.Filename) {
			return true
		}
	}
	return false
}

func matchReceiptWords(s string) bool {
	hay := strings.ToLower(s)
	hay = strings.ReplaceAll(hay, "endabrechnung", " ")
	hay = strings.ReplaceAll(hay, "abrechnung", " ")
	hay = strings.ReplaceAll(hay, "fehlende belege", " ")
	hay = strings.ReplaceAll(hay, "fehlende beleg", " ")
	return matchAny(hay, receiptWords)
}

func receiptCueInBody(msg Message) bool {
	hay := strings.ToLower(msg.Text)
	return matchAny(hay, receiptWords) || matchAny(hay, receiptBodyCues)
}

func looksIntermediary(msg Message) bool {
	hay := strings.ToLower(strings.Join([]string{msg.Subject, msg.Text, msg.From, msg.FromEmail}, "\n"))
	return matchAny(hay, intermediaryCues) || matchAny(hay, []string{
		"projektanfrage", "project request", "gesucht:", "wir suchen", "freelance",
		"freiberuflich", "m/w/d", "m/f/d", "remote / freelance",
	})
}
