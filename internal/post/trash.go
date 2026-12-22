package post

import (
	"strings"

	"github.com/emersion/go-imap"
)

// Common names for the server trash / bin mailbox (last path segment).
var trashMailboxNames = []string{
	"Trash",
	"INBOX.Trash",
	"Deleted Items",
	"Deleted Messages",
	"Deleted",
	"Gelöscht",
	"Geloescht",
	"Gelöschte Elemente",
	"Geloeschte Elemente",
	"Papierkorb",
	"Bin",
}

func detectTrashMailbox(infos []*imap.MailboxInfo) string {
	for _, info := range infos {
		if info == nil || info.Name == "" {
			continue
		}
		for _, attr := range info.Attributes {
			if strings.EqualFold(attr, imap.TrashAttr) {
				return info.Name
			}
		}
	}
	byKey := make(map[string]string, len(infos))
	for _, info := range infos {
		if info == nil || info.Name == "" {
			continue
		}
		byKey[strings.ToLower(info.Name)] = info.Name
		byKey[strings.ToLower(mailboxLeaf(info.Name, info.Delimiter))] = info.Name
	}
	for _, want := range trashMailboxNames {
		if name, ok := byKey[strings.ToLower(want)]; ok {
			return name
		}
		if name, ok := byKey[strings.ToLower(mailboxLeaf(want, "."))]; ok {
			return name
		}
		if name, ok := byKey[strings.ToLower(mailboxLeaf(want, "/"))]; ok {
			return name
		}
	}
	return ""
}

func mailboxLeaf(name, delim string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if delim == "" {
		delim = "/"
	}
	if i := strings.LastIndex(name, delim); i >= 0 && i+len(delim) < len(name) {
		return name[i+len(delim):]
	}
	if delim != "/" {
		if i := strings.LastIndex(name, "/"); i >= 0 && i+1 < len(name) {
			return name[i+1:]
		}
	}
	if delim != "." {
		if i := strings.LastIndex(name, "."); i >= 0 && i+1 < len(name) {
			return name[i+1:]
		}
	}
	return name
}

// isDefaultDeleteAlias reports names that mean "use the server trash folder".
func isDefaultDeleteAlias(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "gelöscht", "geloescht", "trash", "bin", "deleted", "papierkorb",
		"deleted items", "deleted messages", "gelöschte elemente", "geloeschte elemente":
		return true
	default:
		return false
	}
}

// configuredDeletePath maps the settings delete folder onto the real IMAP trash
// mailbox when the setting is empty or a generic alias (Gelöscht / Trash / …).
func configuredDeletePath(configured, trash, delim string) string {
	if delim == "" {
		delim = "/"
	}
	configured = strings.TrimSpace(configured)
	configured = strings.ReplaceAll(configured, "/", delim)
	configured = strings.Trim(configured, delim)
	if configured == "" {
		if trash != "" {
			return trash
		}
		return "Gelöscht"
	}
	parts := strings.Split(configured, delim)
	base := parts[0]
	rest := parts[1:]
	if isDefaultDeleteAlias(base) && trash != "" {
		if len(rest) == 0 {
			return trash
		}
		return trash + delim + strings.Join(rest, delim)
	}
	return configured
}
