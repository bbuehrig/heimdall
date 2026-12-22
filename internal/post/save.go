package post

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9._+-]+`)

func SaveDecision(root string, st Settings, msg Message, dec Decision) ([]string, error) {
	if !dec.SaveNAS {
		return nil, nil
	}
	dec = withReceiptPeriod(st, msg, dec)
	var paths []string
	if dec.SaveFiles {
		dir := filepath.Join(root, filepath.FromSlash(dec.NASDir))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return paths, err
		}
		saved := 0
		for _, att := range msg.Attachments {
			if !isReceiptAttachment(att) {
				continue
			}
			name := uniqueName(dir, sanitizeFileName(att.Filename))
			abs := filepath.Join(dir, name)
			if err := os.WriteFile(abs, att.Data, 0o644); err != nil {
				return paths, err
			}
			paths = append(paths, filepath.ToSlash(filepath.Join(dec.NASDir, name)))
			saved++
		}
		if saved == 0 {
			dec.SaveMail = true
			if dec.MailDir == "" {
				dec.MailDir = dec.NASDir
			}
		}
	}
	if dec.SaveMail {
		mailDir := dec.MailDir
		if mailDir == "" {
			mailDir = dec.NASDir
		}
		dir := filepath.Join(root, filepath.FromSlash(mailDir))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return paths, err
		}
		name := uniqueName(dir, mailFileName(msg, dec))
		abs := filepath.Join(dir, name)
		if err := os.WriteFile(abs, msg.Raw, 0o644); err != nil {
			return paths, err
		}
		paths = append(paths, filepath.ToSlash(filepath.Join(mailDir, name)))
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("nothing saved for %s", dec.Class)
	}
	return paths, nil
}

func isReceiptAttachment(att Attachment) bool {
	return hasReceiptAttachment(Message{Attachments: []Attachment{att}})
}

func fileStamp(msg Message) string {
	t := msg.Date
	if t.IsZero() {
		t = time.Now()
	}
	return t.Local().Format("2006-01-02_1504")
}

func mailBase(msg Message) string {
	base := firstNonEmpty(msg.FromEmail, msg.Subject, "mail")
	return base
}

func mailFileName(msg Message, dec Decision) string {
	if strings.TrimSpace(dec.MailName) != "" {
		return sanitizeMailName(dec.MailName) + ".eml"
	}
	if dec.Class == ClassIntermediary || strings.HasPrefix(dec.Reason, "rule:") {
		return mailDateSubject(msg) + ".eml"
	}
	return fileStamp(msg) + "_" + sanitizeFileName(mailBase(msg)) + ".eml"
}

func mailDateSubject(msg Message) string {
	t := msg.Date
	if t.IsZero() {
		t = time.Now()
	}
	subject := strings.TrimSpace(msg.Subject)
	if subject == "" {
		subject = "ohne Betreff"
	}
	return t.Local().Format("2006-01-02") + " " + sanitizeMailName(subject)
}

func sanitizeMailName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r):
			return -1
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|':
			return '-'
		default:
			return r
		}
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "mail"
	}
	if len([]rune(s)) > 80 {
		s = string([]rune(s)[:80])
	}
	return s
}

func receiptPeriod(msg Message) (string, string) {
	t := msg.Date
	if t.IsZero() {
		t = time.Now()
	}
	local := t.Local()
	return local.Format("2006"), local.Format("01")
}

func withReceiptPeriod(st Settings, msg Message, dec Decision) Decision {
	if dec.Class != ClassReceipt {
		return dec
	}
	year, month := receiptPeriod(msg)
	if dec.NASDir != "" && !strings.HasSuffix(strings.Trim(dec.NASDir, "/"), "/"+year+"/"+month) {
		dec.NASDir = joinRel(dec.NASDir, year, month)
	}
	if dec.MailDir != "" && !strings.HasSuffix(strings.Trim(dec.MailDir, "/"), "/"+year+"/"+month) {
		dec.MailDir = joinRel(dec.MailDir, year, month)
	} else if dec.MailDir == "" && dec.SaveMail {
		dec.MailDir = joinRel(st.Dirs.Root, st.Dirs.ReceiptMails, year, month)
	}
	return dec
}

func sanitizeFileName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	s = unsafeName.ReplaceAllString(s, "_")
	s = strings.Trim(s, "._")
	if s == "" {
		return "datei"
	}
	if len(s) > 80 {
		ext := filepath.Ext(s)
		s = s[:80-len(ext)] + ext
	}
	return s
}

func uniqueName(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	candidate := name
	for i := 2; i < 1000; i++ {
		if _, err := os.Stat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d%s", base, i, ext)
	}
	return fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext)
}
