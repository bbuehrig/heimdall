package post

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

func DefaultSettings() Settings {
	return Settings{
		Enabled:      false,
		PollEvery:    "5m",
		SaveMailCopy: true,
		Dirs: Dirs{
			Root:           "Mail",
			Intermediary:   "Vermittler",
			Correspondence: "Korrespondenz",
			Receipts:       "Belege",
			ReceiptMails:   "Belege/Mails",
			Important:      "Wichtig",
		},
		Folders: Folders{
			Filed:       "Heimdall/Abgelegt",
			Important:   "Heimdall/Wichtig",
			Review:      "Heimdall/Pruefen",
			Unimportant: "Heimdall/Unwichtig",
			Delete:      "Gelöscht",
			Receipts:    "Belege",
		},
		DeleteRules: nil,
		Rules: []MailRule{{
			ID:      "wordpress-subject",
			Name:    "WordPress",
			Enabled: true,
			Subject: "wordpress",
			Action:  ActionDelete,
		}},
		Backup: BackupRules{},
	}
}

func settingsPath(metaRoot string) string {
	return filepath.Join(metaRoot, "imap_settings.json")
}

func LoadSettings(metaRoot string) (Settings, error) {
	def := DefaultSettings()
	raw, err := os.ReadFile(settingsPath(metaRoot))
	if err != nil {
		if os.IsNotExist(err) {
			return def, nil
		}
		return def, err
	}
	var st Settings
	if err := json.Unmarshal(raw, &st); err != nil {
		return def, err
	}
	return normalizeSettings(st), nil
}

func SaveSettings(metaRoot string, st Settings) error {
	st = normalizeSettings(st)
	if err := os.MkdirAll(metaRoot, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	path := settingsPath(metaRoot)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func PublicSettings(st Settings) Settings {
	out := st
	out.Mailboxes = make([]Mailbox, len(st.Mailboxes))
	for i, mb := range st.Mailboxes {
		mb.PasswordSet = mb.Password != ""
		mb.Password = ""
		out.Mailboxes[i] = mb
	}
	return out
}

func MergeSettings(prev, next Settings) Settings {
	if next.Folders.Filed == "" && next.Folders.Review == "" {
		next.Folders = prev.Folders
	}
	if next.DeleteRules == nil {
		next.DeleteRules = prev.DeleteRules
	}
	if next.Rules == nil {
		next.Rules = prev.Rules
	}
	if next.Intermediaries == nil {
		next.Intermediaries = prev.Intermediaries
	}
	if next.Unimportant == nil {
		next.Unimportant = prev.Unimportant
	}
	if next.Backup.Match == nil && next.Backup.Failure == nil && next.Backup.Success == nil {
		next.Backup = prev.Backup
	}
	next = normalizeSettings(next)
	prevByID := map[string]Mailbox{}
	for _, mb := range prev.Mailboxes {
		prevByID[mb.ID] = mb
	}
	for i, mb := range next.Mailboxes {
		if mb.Password == "" {
			if old, ok := prevByID[mb.ID]; ok {
				mb.Password = old.Password
			}
		}
		next.Mailboxes[i] = mb
	}
	return next
}

func normalizeSettings(st Settings) Settings {
	def := DefaultSettings()
	if strings.TrimSpace(st.PollEvery) == "" {
		st.PollEvery = def.PollEvery
	}
	if _, err := time.ParseDuration(st.PollEvery); err != nil {
		st.PollEvery = def.PollEvery
	}
	st.Dirs.Root = firstNonEmpty(st.Dirs.Root, def.Dirs.Root)
	st.Dirs.Intermediary = firstNonEmpty(st.Dirs.Intermediary, def.Dirs.Intermediary)
	st.Dirs.Correspondence = firstNonEmpty(st.Dirs.Correspondence, def.Dirs.Correspondence)
	st.Dirs.Receipts = firstNonEmpty(st.Dirs.Receipts, def.Dirs.Receipts)
	st.Dirs.ReceiptMails = firstNonEmpty(st.Dirs.ReceiptMails, def.Dirs.ReceiptMails)
	st.Dirs.Important = firstNonEmpty(st.Dirs.Important, def.Dirs.Important)
	st.Folders.Filed = firstNonEmpty(st.Folders.Filed, def.Folders.Filed)
	st.Folders.Important = firstNonEmpty(st.Folders.Important, def.Folders.Important)
	st.Folders.Review = firstNonEmpty(st.Folders.Review, def.Folders.Review)
	st.Folders.Unimportant = firstNonEmpty(st.Folders.Unimportant, def.Folders.Unimportant)
	st.Folders.Delete = firstNonEmpty(st.Folders.Delete, def.Folders.Delete)
	st.Folders.Receipts = firstNonEmpty(st.Folders.Receipts, def.Folders.Receipts)
	if st.DeleteRules == nil {
		st.DeleteRules = []DeleteRule{}
	}
	if st.Rules == nil {
		st.Rules = append([]MailRule(nil), def.Rules...)
	}
	st.Rules = normalizeRules(st.Rules)
	st.Intermediaries = cleanList(st.Intermediaries)
	st.Unimportant = cleanList(st.Unimportant)
	st.Backup.Match = cleanList(st.Backup.Match)
	st.Backup.Failure = cleanList(st.Backup.Failure)
	st.Backup.Success = cleanList(st.Backup.Success)
	for i, rule := range st.DeleteRules {
		rule.Name = strings.TrimSpace(rule.Name)
		rule.Folder = sanitizeFolderPart(firstNonEmpty(rule.Folder, rule.Name, fmt.Sprintf("Regel%d", i+1)))
		rule.Contains = cleanList(rule.Contains)
		st.DeleteRules[i] = rule
	}
	for i, mb := range st.Mailboxes {
		if strings.TrimSpace(mb.ID) == "" {
			mb.ID = uuid.NewString()
		}
		mb.Name = strings.TrimSpace(mb.Name)
		mb.Host = strings.TrimSpace(mb.Host)
		mb.User = strings.TrimSpace(mb.User)
		mb.Inbox = firstNonEmpty(strings.TrimSpace(mb.Inbox), "INBOX")
		if mb.Port <= 0 {
			if mb.TLS {
				mb.Port = 993
			} else {
				mb.Port = 143
			}
		}
		if mb.Name == "" {
			mb.Name = firstNonEmpty(mb.User, mb.Host, mb.ID)
		}
		st.Mailboxes[i] = mb
	}
	return st
}

func (st Settings) PollDuration() time.Duration {
	d, err := time.ParseDuration(st.PollEvery)
	if err != nil || d < 30*time.Second {
		return 5 * time.Minute
	}
	return d
}

func cleanList(in []string) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func normalizeRules(in []MailRule) []MailRule {
	out := make([]MailRule, 0, len(in))
	for i, rule := range in {
		rule.Name = strings.TrimSpace(rule.Name)
		rule.From = strings.ToLower(strings.TrimSpace(rule.From))
		rule.Domain = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(rule.Domain), "@"))
		rule.Subject = strings.TrimSpace(rule.Subject)
		rule.Body = strings.TrimSpace(rule.Body)
		rule.Folder = strings.Trim(strings.ReplaceAll(rule.Folder, "\\", "/"), "/")
		rule.Action = strings.ToLower(strings.TrimSpace(rule.Action))
		if rule.Action != ActionFile && rule.Action != ActionDelete && rule.Action != ActionOverview {
			rule.Action = ActionOverview
		}
		if rule.ID == "" {
			rule.ID = uuid.NewString()
		}
		if rule.Name == "" {
			rule.Name = fmt.Sprintf("Regel %d", i+1)
		}
		if rule.From == "" && rule.Domain == "" && rule.Subject == "" && rule.Body == "" {
			continue
		}
		out = append(out, rule)
	}
	return out
}

func sanitizeFolderPart(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, "\\", "-")
	if s == "" {
		return "Sonstiges"
	}
	return s
}
