package post

import "strings"

func resolveMailboxName(name, delim, prefix string) string {
	if delim == "" {
		delim = "/"
	}
	name = strings.TrimSpace(name)
	name = strings.Trim(name, "/.")
	if name == "" {
		return ""
	}
	name = strings.ReplaceAll(name, "/", delim)
	if prefix != "" && !strings.EqualFold(name, "INBOX") && !hasMailboxPrefix(name, prefix) {
		name = prefix + name
	}
	return name
}

func personalPrefix(names []string, delim string) string {
	if delim == "" {
		delim = "/"
	}
	inboxPrefix := "INBOX" + delim
	children, others := 0, 0
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || strings.EqualFold(name, "INBOX") {
			continue
		}
		if hasMailboxPrefix(name, inboxPrefix) {
			children++
			continue
		}
		others++
	}
	if children > 0 && others == 0 {
		return inboxPrefix
	}
	return ""
}

func mailboxParents(name, delim string) []string {
	if delim == "" {
		delim = "/"
	}
	name = strings.Trim(name, delim)
	if name == "" {
		return nil
	}
	parts := strings.Split(name, delim)
	var out []string
	var acc []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		acc = append(acc, part)
		out = append(out, strings.Join(acc, delim))
	}
	return out
}

func hasMailboxPrefix(name, prefix string) bool {
	return strings.HasPrefix(strings.ToUpper(name), strings.ToUpper(prefix))
}

func mailboxAlreadyExists(err error) bool {
	if err == nil {
		return true
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "nonexistent") || strings.Contains(msg, "does not exist") || strings.Contains(msg, "doesn't exist") {
		return false
	}
	return strings.Contains(msg, "already exists") || strings.Contains(msg, "mailbox exists") || strings.Contains(msg, "[alreadyexists]")
}

func inboxPrefixHint(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "prefixed with: inbox") || strings.Contains(msg, "nonexistent namespace")
}
