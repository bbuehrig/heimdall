package post

import (
	"path"
	"strings"
)

var receiptExt = map[string]struct{}{
	".pdf": {}, ".png": {}, ".jpg": {}, ".jpeg": {}, ".tif": {}, ".tiff": {}, ".webp": {},
}

var backupMatch = []string{
	"backup", "sicherung", "hyper backup", "snapshot replication", "datensicherung",
}

var backupFailure = []string{
	"fehlgeschlagen", "failed", "nicht möglich", "nicht moeglich", "nicht erfolgreich",
	"error", "unsuccessful", "failure", "abgebrochen", "übersprungen", "uebersprungen",
}

var backupSuccess = []string{
	"erfolgreich", "successful", "completed", "abgeschlossen", "succeeded", "ohne fehler",
}

var wordpressCues = []string{
	"wordpress", "[wordpress]", "wp-cron", "plugin aktualisiert", "plugin updated",
	"a new comment", "neuer kommentar auf",
}

var intermediaryCues = []string{
	"vermittler", "vermittlung", "projektanfrage", "projekt-anfrage", "ausschreibung",
	"projektbörse", "projektboerse", "freiberufler gesucht", "freelancer gesucht",
	"wir suchen einen", "wir suchen eine", "anfrage für ein projekt", "ihre projektanfrage",
	"freelance.de", "gulp.de", "malt.com",
}

var correspondenceCues = []string{
	"steuerberater", "steuerberatung", "steuerkanzlei", "lohnbuchhaltung",
	"jahresabschluss", "finanzbuchhaltung",
}

// Classify decides how to handle a parsed mail using built-in recognition.
// Manual sender lists are not required. Training and HUGINN run in the service.
func Classify(st Settings, msg Message) Decision {
	st = normalizeSettings(st)
	hay := haystack(msg)

	if matchAny(hay, backupMatch) {
		switch {
		case matchAny(hay, backupFailure):
			return DecisionFor(st, ClassImportant, "backup-failed")
		case matchAny(hay, backupSuccess):
			return deleteDecision(st, "Backup", "backup-ok")
		default:
			return DecisionFor(st, ClassReview, "backup-unclear")
		}
	}

	if matchAny(hay, wordpressCues) {
		return deleteDecision(st, "Wordpress", "wordpress")
	}

	if isReceipt(msg, hay) {
		return receiptDecision(st, msg, "receipt")
	}

	if matchAny(hay, intermediaryCues) {
		return DecisionFor(st, ClassIntermediary, "intermediary")
	}

	if matchAny(hay, correspondenceCues) {
		return DecisionFor(st, ClassCorrespondence, "correspondence")
	}

	return DecisionFor(st, ClassReview, "unclassified")
}

// DecisionFor maps a class onto NAS and IMAP destinations.
func DecisionFor(st Settings, class, reason string) Decision {
	st = normalizeSettings(st)
	switch class {
	case ClassReceipt:
		return Decision{
			Class: ClassReceipt, Reason: reason,
			IMAPFolder: st.Folders.Filed, SaveNAS: true, SaveFiles: true,
			SaveMail: st.SaveMailCopy, NASDir: joinRel(st.Dirs.Root, st.Dirs.Receipts),
			MailDir: joinRel(st.Dirs.Root, st.Dirs.ReceiptMails),
		}
	case ClassIntermediary:
		return Decision{
			Class: ClassIntermediary, Reason: reason,
			IMAPFolder: st.Folders.Filed, SaveNAS: true, SaveMail: true,
			NASDir: joinRel(st.Dirs.Root, st.Dirs.Intermediary),
		}
	case ClassCorrespondence:
		return Decision{
			Class: ClassCorrespondence, Reason: reason,
			IMAPFolder: st.Folders.Filed, SaveNAS: true, SaveMail: true,
			NASDir: joinRel(st.Dirs.Root, st.Dirs.Correspondence),
		}
	case ClassImportant:
		return Decision{
			Class: ClassImportant, Reason: reason,
			IMAPFolder: st.Folders.Important, SaveNAS: true, SaveMail: true,
			NASDir: joinRel(st.Dirs.Root, st.Dirs.Important),
		}
	case ClassDelete:
		folder := "System"
		switch {
		case strings.Contains(reason, "wordpress"):
			folder = "Wordpress"
		case strings.Contains(reason, "backup"):
			folder = "Backup"
		}
		return deleteDecision(st, folder, reason)
	case ClassUnimportant:
		return Decision{
			Class: ClassUnimportant, Reason: reason,
			IMAPFolder: st.Folders.Unimportant,
		}
	default:
		return Decision{
			Class: ClassReview, Reason: reason,
			IMAPFolder: st.Folders.Review,
		}
	}
}

func deleteDecision(st Settings, folder, reason string) Decision {
	return Decision{
		Class: ClassDelete, Reason: reason,
		IMAPFolder: joinIMAP(st.Folders.Delete, folder),
	}
}

func haystack(msg Message) string {
	return strings.ToLower(strings.Join([]string{msg.From, msg.FromEmail, msg.Subject, msg.Text}, "\n"))
}

func matchAny(hay string, needles []string) bool {
	for _, n := range needles {
		n = strings.ToLower(strings.TrimSpace(n))
		if n != "" && strings.Contains(hay, n) {
			return true
		}
	}
	return false
}

func isReceipt(msg Message, hay string) bool {
	if hasReceiptAttachment(msg) {
		return true
	}
	return matchAny(hay, receiptWords)
}

func receiptLooksClear(msg Message) bool {
	return hasReceiptAttachment(msg) && matchAny(haystack(msg), receiptWords)
}

func receiptDecision(st Settings, msg Message, reason string) Decision {
	dec := DecisionFor(st, ClassReceipt, reason)
	if receiptLooksClear(msg) {
		if !hasReceiptAttachment(msg) || st.SaveMailCopy {
			dec.SaveMail = true
		}
		return dec
	}
	dec.Pending = true
	dec.SaveNAS = false
	dec.SaveFiles = false
	dec.SaveMail = false
	dec.IMAPFolder = st.Folders.Review
	return dec
}

func intermediaryCompany(msg Message) string {
	if name := displayName(msg.From); name != "" {
		return sanitizeParty(name)
	}
	if domain := emailDomain(msg.FromEmail); domain != "" {
		return sanitizeParty(domain)
	}
	return "Sonstiges"
}

func hasReceiptAttachment(msg Message) bool {
	for _, att := range msg.Attachments {
		ext := strings.ToLower(path.Ext(att.Filename))
		if _, ok := receiptExt[ext]; ok {
			return true
		}
		ct := strings.ToLower(att.ContentType)
		if strings.Contains(ct, "pdf") || strings.HasPrefix(ct, "image/") {
			return true
		}
	}
	return false
}

// attachmentContentType picks a browser-friendly type for previews.
func attachmentContentType(filename, declared string, data []byte) string {
	declared = strings.ToLower(strings.TrimSpace(strings.Split(declared, ";")[0]))
	if declared != "" && declared != "application/octet-stream" && declared != "binary/octet-stream" {
		if strings.Contains(declared, "pdf") || strings.HasPrefix(declared, "image/") {
			return declared
		}
	}
	ext := strings.ToLower(path.Ext(filename))
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".tif", ".tiff":
		return "image/tiff"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	}
	if len(data) >= 5 && string(data[:5]) == "%PDF-" {
		return "application/pdf"
	}
	if len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n" {
		return "image/png"
	}
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "image/jpeg"
	}
	if declared != "" {
		return declared
	}
	return "application/octet-stream"
}

func joinRel(parts ...string) string {
	var clean []string
	for _, p := range parts {
		p = strings.Trim(strings.ReplaceAll(p, "\\", "/"), "/")
		if p != "" {
			clean = append(clean, p)
		}
	}
	return strings.Join(clean, "/")
}

func joinIMAP(parts ...string) string {
	return joinRel(parts...)
}

func validClass(class string) bool {
	switch class {
	case ClassReceipt, ClassIntermediary, ClassCorrespondence, ClassImportant, ClassReview, ClassUnimportant, ClassDelete:
		return true
	}
	return false
}
