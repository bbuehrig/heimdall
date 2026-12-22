package post

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

type imapSession struct {
	c      *client.Client
	delim  string
	prefix string
	trash  string // server Trash / Bin mailbox from LIST (\Trash or common name)
}

func openIMAP(mb Mailbox) (*imapSession, error) {
	addr := net.JoinHostPort(mb.Host, fmt.Sprintf("%d", mb.Port))
	var (
		c   *client.Client
		err error
	)
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	if mb.TLS || mb.Port == 993 {
		c, err = client.DialWithDialerTLS(dialer, addr, &tls.Config{ServerName: mb.Host, MinVersion: tls.VersionTLS12})
	} else {
		c, err = client.DialWithDialer(dialer, addr)
		if err == nil {
			_ = c.StartTLS(&tls.Config{ServerName: mb.Host, MinVersion: tls.VersionTLS12})
		}
	}
	if err != nil {
		return nil, err
	}
	if err := c.Login(mb.User, mb.Password); err != nil {
		_ = c.Logout()
		return nil, err
	}
	sess := &imapSession{c: c, delim: "/"}
	sess.discoverNamespace()
	return sess, nil
}

func (s *imapSession) Close() {
	if s != nil && s.c != nil {
		_ = s.c.Logout()
	}
}

func (s *imapSession) discoverNamespace() {
	infos, err := s.listMailboxes()
	if err != nil {
		return
	}
	var names []string
	for _, info := range infos {
		if info == nil {
			continue
		}
		if info.Delimiter != "" {
			s.delim = info.Delimiter
		}
		if info.Name != "" {
			names = append(names, info.Name)
		}
	}
	if s.delim == "" {
		s.delim = "/"
	}
	s.prefix = personalPrefix(names, s.delim)
	s.trash = detectTrashMailbox(infos)
}

func (s *imapSession) listMailboxes() ([]*imap.MailboxInfo, error) {
	ch := make(chan *imap.MailboxInfo, 32)
	done := make(chan error, 1)
	go func() { done <- s.c.List("", "*", ch) }()
	var out []*imap.MailboxInfo
	for info := range ch {
		if info != nil {
			out = append(out, info)
		}
	}
	return out, <-done
}

func (s *imapSession) folder(name string) string {
	return resolveMailboxName(name, s.delim, s.prefix)
}

func (s *imapSession) ensureFolder(name string) error {
	resolved := s.folder(name)
	if resolved == "" {
		return fmt.Errorf("empty imap folder")
	}
	if err := s.createHierarchy(resolved); err != nil {
		if s.prefix == "" && inboxPrefixHint(err) {
			s.prefix = "INBOX" + s.delim
			resolved = s.folder(name)
			if err = s.createHierarchy(resolved); err != nil {
				return err
			}
		} else {
			return err
		}
	}
	_ = s.c.Subscribe(resolved)
	return nil
}

// resolveDeleteFolder maps the configured delete folder onto the server trash
// mailbox (special-use \Trash or common Bin/Gelöscht/Trash names).
func (s *imapSession) resolveDeleteFolder(configured string) (string, error) {
	path := configuredDeletePath(configured, s.trash, s.delim)
	if path == "" {
		return "", fmt.Errorf("empty imap trash folder")
	}
	// Existing server trash: move into it as-is, do not create a parallel "Gelöscht".
	if s.trash != "" && (strings.EqualFold(path, s.trash) || strings.HasPrefix(strings.ToLower(path), strings.ToLower(s.trash+s.delim))) {
		if strings.EqualFold(path, s.trash) {
			return s.trash, nil
		}
		if err := s.ensureFolder(path); err != nil {
			return "", err
		}
		return s.folder(path), nil
	}
	if err := s.ensureFolder(path); err != nil {
		return "", err
	}
	return s.folder(path), nil
}

func (s *imapSession) moveUIDTo(uid uint32, resolvedDest string) error {
	resolvedDest = strings.TrimSpace(resolvedDest)
	if resolvedDest == "" {
		return fmt.Errorf("empty imap folder")
	}
	seq := new(imap.SeqSet)
	seq.AddNum(uid)
	if ok, _ := s.c.Support("MOVE"); ok {
		return s.c.UidMove(seq, resolvedDest)
	}
	if err := s.c.UidCopy(seq, resolvedDest); err != nil {
		return err
	}
	item := imap.FormatFlagsOp(imap.AddFlags, true)
	if err := s.c.UidStore(seq, item, []interface{}{imap.DeletedFlag}, nil); err != nil {
		return err
	}
	return s.c.Expunge(nil)
}

func (s *imapSession) createHierarchy(name string) error {
	for _, partial := range mailboxParents(name, s.delim) {
		if strings.EqualFold(partial, "INBOX") {
			continue
		}
		err := s.c.Create(partial)
		if err != nil && !mailboxAlreadyExists(err) {
			return err
		}
	}
	return nil
}

func (s *imapSession) fetchInbox(inbox string) ([]Message, error) {
	mbox, err := s.c.Select(inbox, false)
	if err != nil {
		return nil, err
	}
	if mbox.Messages == 0 {
		return nil, nil
	}
	criteria := imap.NewSearchCriteria()
	uids, err := s.c.UidSearch(criteria)
	if err != nil {
		return nil, err
	}
	if len(uids) == 0 {
		return nil, nil
	}
	seq := new(imap.SeqSet)
	seq.AddNum(uids...)
	section := &imap.BodySectionName{Peek: true}
	items := []imap.FetchItem{imap.FetchUid, imap.FetchEnvelope, section.FetchItem()}
	ch := make(chan *imap.Message, 16)
	done := make(chan error, 1)
	go func() { done <- s.c.UidFetch(seq, items, ch) }()
	var out []Message
	for raw := range ch {
		if raw == nil {
			continue
		}
		r := raw.GetBody(section)
		if r == nil {
			continue
		}
		body, err := io.ReadAll(r)
		if err != nil {
			continue
		}
		msg, err := ParseMessage(raw.Uid, body)
		if err != nil {
			msg = Message{UID: raw.Uid, Raw: body, Date: time.Now()}
			if raw.Envelope != nil {
				msg.Subject = raw.Envelope.Subject
				msg.MessageID = raw.Envelope.MessageId
				msg.Date = raw.Envelope.Date
				if len(raw.Envelope.From) > 0 {
					msg.FromEmail = strings.ToLower(raw.Envelope.From[0].Address())
					msg.From = raw.Envelope.From[0].Address()
				}
			}
		}
		out = append(out, msg)
	}
	if err := <-done; err != nil {
		return out, err
	}
	return out, nil
}

func (s *imapSession) selectInbox(inbox string) error {
	_, err := s.c.Select(inbox, false)
	return err
}

func (s *imapSession) selectFolder(name string) error {
	_, err := s.c.Select(s.folder(name), false)
	return err
}

func (s *imapSession) flagUID(uid uint32) error {
	seq := new(imap.SeqSet)
	seq.AddNum(uid)
	item := imap.FormatFlagsOp(imap.AddFlags, true)
	if err := s.c.UidStore(seq, item, filedMailFlags(), nil); err != nil {
		// Color bits are optional; the standard flag still marks the mail.
		if err := s.c.UidStore(seq, item, []interface{}{imap.FlaggedFlag}, nil); err != nil {
			return err
		}
	}
	_ = s.c.UidStore(seq, item, []interface{}{filedMailKeyword}, nil)
	return nil
}

func (s *imapSession) searchMessageID(folder, messageID string) (uint32, error) {
	if _, err := s.c.Select(folder, false); err != nil {
		if err := s.selectFolder(folder); err != nil {
			return 0, err
		}
	}
	criteria := imap.NewSearchCriteria()
	criteria.Header.Set("Message-Id", messageID)
	uids, err := s.c.UidSearch(criteria)
	if err != nil {
		return 0, err
	}
	if len(uids) == 0 {
		return 0, fmt.Errorf("message not found")
	}
	return uids[0], nil
}

func (s *imapSession) deleteUID(uid uint32) error {
	seq := new(imap.SeqSet)
	seq.AddNum(uid)
	item := imap.FormatFlagsOp(imap.AddFlags, true)
	if err := s.c.UidStore(seq, item, []interface{}{imap.DeletedFlag}, nil); err != nil {
		return err
	}
	return s.c.Expunge(nil)
}

func (s *imapSession) moveUID(uid uint32, dest string) error {
	if err := s.ensureFolder(dest); err != nil {
		return err
	}
	return s.moveUIDTo(uid, s.folder(dest))
}

func (s *imapSession) inboxCount(inbox string) int {
	mbox, err := s.c.Select(inbox, true)
	if err != nil {
		return 0
	}
	return int(mbox.Messages)
}
