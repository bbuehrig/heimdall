package post

import (
	"net/url"
	"strings"
	"unicode"
)

// Contact is a known counterpart used to recognize correspondence.
type Contact struct {
	Name    string
	Emails  []string
	Domains []string
	Aliases []string
}

// SetContacts supplies known customers or other counterparts. Optional.
func (s *Service) SetContacts(load func() []Contact) {
	s.mu.Lock()
	s.contacts = load
	s.mu.Unlock()
}

func (s *Service) loadContacts() []Contact {
	s.mu.Lock()
	load := s.contacts
	s.mu.Unlock()
	if load == nil {
		return nil
	}
	return load()
}

func matchContact(contacts []Contact, msg Message) (Contact, bool) {
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	domain := emailDomain(from)
	hay := strings.ToLower(strings.TrimSpace(msg.From + " " + msg.FromEmail + " " + msg.Subject))
	var domainHit Contact
	var domainOK bool
	for _, c := range contacts {
		for _, email := range c.Emails {
			if strings.ToLower(strings.TrimSpace(email)) == from && from != "" {
				return c, true
			}
		}
		if domain != "" && !publicMailboxDomain(domain) {
			for _, d := range c.Domains {
				if strings.EqualFold(strings.TrimSpace(d), domain) {
					domainHit, domainOK = c, true
				}
			}
		}
		aliases := append(companyAliases(c.Name), c.Aliases...)
		for _, alias := range aliases {
			alias = strings.ToLower(strings.TrimSpace(alias))
			if len([]rune(alias)) >= 4 && strings.Contains(hay, alias) {
				return c, true
			}
		}
	}
	return domainHit, domainOK
}

func correspondenceParty(msg Message, contacts []Contact) string {
	if c, ok := matchContact(contacts, msg); ok {
		return sanitizeParty(c.Name)
	}
	if name := displayName(msg.From); name != "" {
		return sanitizeParty(name)
	}
	if domain := emailDomain(msg.FromEmail); domain != "" {
		return sanitizeParty(domain)
	}
	return "Sonstiges"
}

func (s *Service) withParty(st Settings, msg Message, dec Decision) Decision {
	st = normalizeSettings(st)
	if dec.DeleteIMAP || dec.Pending || strings.HasPrefix(dec.Reason, "rule:") {
		return dec
	}
	if dec.Class == ClassReceipt {
		return receiptDecision(st, msg, firstNonEmpty(dec.Reason, "receipt"))
	}
	if dec.Class == ClassIntermediary {
		base := joinRel(st.Dirs.Root, st.Dirs.Intermediary)
		dec.NASDir = joinRel(base, intermediaryCompany(msg))
		dec.MailDir = dec.NASDir
		dec.MailName = mailDateSubject(msg)
		dec.SaveNAS = true
		dec.SaveMail = true
		if dec.IMAPFolder == "" {
			dec.IMAPFolder = st.Folders.Filed
		}
		return dec
	}
	if dec.Class != ClassCorrespondence {
		return dec
	}
	base := joinRel(st.Dirs.Root, st.Dirs.Correspondence)
	if strings.TrimSpace(dec.NASDir) == "" {
		dec.NASDir = base
	}
	dec.NASDir = joinRel(base, correspondenceParty(msg, s.loadContacts()))
	dec.SaveNAS = true
	dec.SaveMail = true
	if dec.IMAPFolder == "" {
		dec.IMAPFolder = st.Folders.Filed
	}
	return dec
}

func displayName(from string) string {
	from = strings.TrimSpace(from)
	if from == "" {
		return ""
	}
	if i := strings.Index(from, "<"); i > 0 {
		return strings.Trim(strings.TrimSpace(from[:i]), `"'`)
	}
	if strings.Contains(from, "@") {
		return ""
	}
	return from
}

func emailDomain(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if i := strings.LastIndex(email, "@"); i >= 0 && i+1 < len(email) {
		return email[i+1:]
	}
	return ""
}

func websiteDomain(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	return strings.TrimPrefix(host, "www.")
}

func companyAliases(name string) []string {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	out := []string{name}
	trimmed := name
	for _, suffix := range []string{" gmbh", " ag", " kg", " ug", " e.v.", " e.v", " ev", " eg", " e.g."} {
		lower := strings.ToLower(trimmed)
		if strings.HasSuffix(lower, suffix) {
			trimmed = strings.TrimSpace(trimmed[:len(trimmed)-len(suffix)])
			break
		}
	}
	if trimmed != "" && !strings.EqualFold(trimmed, name) && len([]rune(trimmed)) >= 4 {
		out = append(out, trimmed)
	}
	return out
}

func sanitizeParty(s string) string {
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
		return "Sonstiges"
	}
	if len([]rune(s)) > 60 {
		s = string([]rune(s)[:60])
	}
	return s
}
