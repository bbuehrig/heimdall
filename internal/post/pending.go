package post

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (s *Service) pendingDir() string {
	return filepath.Join(s.metaRoot, "post", "pending")
}

func (s *Service) pendingMetaPath(id string) string {
	return filepath.Join(s.pendingDir(), id+".json")
}

func (s *Service) pendingRawPath(id string) string {
	return filepath.Join(s.pendingDir(), id+".eml")
}

func (s *Service) pendingAttPath(id string, index int) string {
	return filepath.Join(s.pendingDir(), fmt.Sprintf("%s-%d.bin", id, index))
}

func (s *Service) storePending(entry JournalEntry, msg Message) error {
	if err := os.MkdirAll(s.pendingDir(), 0o755); err != nil {
		return err
	}
	item := PendingReceipt{
		ID: entry.ID, MailboxID: entry.MailboxID, Mailbox: entry.Mailbox,
		MessageID: entry.MessageID, UID: entry.UID, From: entry.From,
		FromEmail: entry.FromEmail, Subject: entry.Subject, Date: entry.Date,
		Text: strings.TrimSpace(mailTextForLLM(msg)),
		HTML: strings.TrimSpace(msg.HTML),
	}
	for i, att := range msg.Attachments {
		if !isDocumentAttachment(att) {
			continue
		}
		if err := os.WriteFile(s.pendingAttPath(entry.ID, i), att.Data, 0o600); err != nil {
			return err
		}
		item.Attachments = append(item.Attachments, PendingAttachment{
			Index: i, Filename: att.Filename,
			ContentType: attachmentContentType(att.Filename, att.ContentType, att.Data),
			Size:        len(att.Data),
		})
	}
	if err := os.WriteFile(s.pendingRawPath(entry.ID), msg.Raw, 0o600); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.pendingMetaPath(entry.ID), raw, 0o600)
}

func (s *Service) loadPending(id string) (PendingReceipt, Message, error) {
	raw, err := os.ReadFile(s.pendingMetaPath(id))
	if err != nil {
		return PendingReceipt{}, Message{}, err
	}
	var item PendingReceipt
	if err := json.Unmarshal(raw, &item); err != nil {
		return PendingReceipt{}, Message{}, err
	}
	eml, err := os.ReadFile(s.pendingRawPath(id))
	if err != nil {
		return item, Message{}, err
	}
	msg, err := ParseMessage(item.UID, eml)
	if err != nil {
		msg = Message{UID: item.UID, Raw: eml, Subject: item.Subject, From: item.From, FromEmail: item.FromEmail, Date: item.Date, Text: item.Text, MessageID: item.MessageID}
	}
	for i := range msg.Attachments {
		if data, err := os.ReadFile(s.pendingAttPath(id, i)); err == nil {
			msg.Attachments[i].Data = data
		}
	}
	return item, msg, nil
}

func (s *Service) removePending(id string) {
	_ = os.Remove(s.pendingMetaPath(id))
	_ = os.Remove(s.pendingRawPath(id))
	matches, _ := filepath.Glob(filepath.Join(s.pendingDir(), id+"-*.bin"))
	for _, path := range matches {
		_ = os.Remove(path)
	}
}

// Receipts lists mails waiting for receipt confirmation.
func (s *Service) Receipts() ([]PendingReceipt, error) {
	entries, err := os.ReadDir(s.pendingDir())
	if err != nil {
		if os.IsNotExist(err) {
			return []PendingReceipt{}, nil
		}
		return nil, err
	}
	out := []PendingReceipt{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		item, _, err := s.loadPending(id)
		if err != nil {
			continue
		}
		item.Text = ""
		item.OpenURL = mailOpenURL(item.MessageID)
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.After(out[j].Date)
		}
		return out[i].Subject < out[j].Subject
	})
	return out, nil
}

// ReceiptDetail returns one pending receipt including mail text.
func (s *Service) ReceiptDetail(id string) (PendingReceipt, error) {
	item, msg, err := s.loadPending(id)
	if err != nil {
		return item, err
	}
	if text := strings.TrimSpace(mailTextForLLM(msg)); text != "" {
		item.Text = text
	}
	if html := strings.TrimSpace(msg.HTML); html != "" {
		item.HTML = html
	} else if item.HTML == "" && looksLikeHTML(item.Text) {
		item.HTML = item.Text
		item.Text = stripHTML(stripStyleBlocks(item.Text))
	}
	for i := range item.Attachments {
		att := item.Attachments[i]
		var data []byte
		if att.Index >= 0 && att.Index < len(msg.Attachments) {
			data = msg.Attachments[att.Index].Data
		}
		item.Attachments[i].ContentType = attachmentContentType(att.Filename, att.ContentType, data)
	}
	item.OpenURL = mailOpenURL(item.MessageID)
	return item, nil
}

func looksLikeHTML(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "<html") || strings.Contains(lower, "<body") || strings.Contains(lower, "<table") || strings.Contains(lower, "<div")
}

// ReceiptFile returns one stored attachment.
func (s *Service) ReceiptFile(id string, index int) (PendingAttachment, []byte, error) {
	item, msg, err := s.loadPending(id)
	if err != nil {
		return PendingAttachment{}, nil, err
	}
	for _, att := range item.Attachments {
		if att.Index == index {
			var data []byte
			if index >= 0 && index < len(msg.Attachments) && len(msg.Attachments[index].Data) > 0 {
				data = msg.Attachments[index].Data
			} else {
				var err error
				data, err = os.ReadFile(s.pendingAttPath(id, index))
				if err != nil {
					return PendingAttachment{}, nil, err
				}
			}
			att.ContentType = attachmentContentType(att.Filename, att.ContentType, data)
			return att, data, nil
		}
	}
	return PendingAttachment{}, nil, fmt.Errorf("attachment not found")
}

// ConfirmReceipt files a pending mail as a receipt.
func (s *Service) ConfirmReceipt(id string) (JournalEntry, error) {
	item, msg, err := s.loadPending(id)
	if err != nil {
		return JournalEntry{}, err
	}
	st := s.snapshot()
	dec := DecisionFor(st, ClassReceipt, "confirmed")
	if !hasReceiptAttachment(msg) || st.SaveMailCopy {
		dec.SaveMail = true
	}
	paths, err := SaveDecision(s.watchRoot, st, msg, dec)
	if err != nil {
		return JournalEntry{}, err
	}
	entry, err := s.journalByID(id)
	if err != nil {
		entry = JournalEntry{
			ID: item.ID, MailboxID: item.MailboxID, Mailbox: item.Mailbox,
			MessageID: item.MessageID, UID: item.UID, From: item.From,
			FromEmail: item.FromEmail, Subject: item.Subject, Date: item.Date,
			ProcessedAt: time.Now().UTC(),
		}
	}
	entry.Class = ClassReceipt
	entry.Reason = "receipt:confirmed"
	entry.Rule = "Beleg"
	entry.Action = "receipt"
	entry.Result = "filed"
	entry.IMAPFolder = st.Folders.Receipts
	entry.Paths = paths
	entry.Pending = false
	entry.Error = ""
	entry.ProcessedAt = time.Now().UTC()
	if mb, ok := s.mailboxByID(item.MailboxID); ok {
		if moveErr := s.moveInboxMail(mb, item, st.Folders.Receipts); moveErr != nil {
			entry.Error = moveErr.Error()
			entry.Result = "error"
		}
	}
	if err := s.appendSeen(s.filedReceiptsPath(), seenRecord{MailboxID: item.MailboxID, MessageID: item.MessageID, UID: item.UID}); err != nil {
		return JournalEntry{}, err
	}
	_ = s.appendReceiptTraining(msg, true)
	if err := s.appendJournal(entry); err != nil {
		return JournalEntry{}, err
	}
	s.removePending(id)
	return entry, nil
}

// RejectReceipt leaves a mail in the inbox and remembers that it is not a receipt.
func (s *Service) RejectReceipt(id string) (JournalEntry, error) {
	item, msg, err := s.loadPending(id)
	if err != nil {
		return JournalEntry{}, err
	}
	if err := s.appendSeen(s.rejectedPath(), seenRecord{MailboxID: item.MailboxID, MessageID: item.MessageID, UID: item.UID}); err != nil {
		return JournalEntry{}, err
	}
	_ = s.appendReceiptTraining(msg, false)
	s.removePending(id)
	entry := JournalEntry{
		ID: item.ID, MailboxID: item.MailboxID, Mailbox: item.Mailbox,
		MessageID: item.MessageID, UID: item.UID, From: item.From,
		FromEmail: item.FromEmail, Subject: item.Subject, Date: item.Date,
		Reason: "not-receipt", Result: "inbox",
	}
	if mb, ok := s.mailboxByID(item.MailboxID); ok {
		if ruleErr := s.applyRulesAfterReject(mb, msg); ruleErr != nil {
			entry.Error = ruleErr.Error()
		}
	}
	return entry, nil
}

func (s *Service) journalByID(id string) (JournalEntry, error) {
	entries, err := s.readJournal()
	if err != nil {
		return JournalEntry{}, err
	}
	for _, e := range entries {
		if e.ID == id {
			return e, nil
		}
	}
	return JournalEntry{}, fmt.Errorf("journal entry not found")
}

func (s *Service) mailboxByID(id string) (Mailbox, bool) {
	st := s.snapshot()
	for _, mb := range st.Mailboxes {
		if mb.ID == id {
			return mb, true
		}
	}
	return Mailbox{}, false
}

func (s *Service) moveInboxMail(mb Mailbox, item PendingReceipt, dest string) error {
	sess, err := openIMAP(mb)
	if err != nil {
		return err
	}
	defer sess.Close()
	inbox := firstNonEmpty(mb.Inbox, "INBOX")
	if err := sess.selectInbox(inbox); err != nil {
		return err
	}
	if item.MessageID != "" {
		if uid, err := sess.searchMessageID(inbox, item.MessageID); err == nil && uid > 0 {
			if err := sess.selectInbox(inbox); err != nil {
				return err
			}
			return sess.moveUID(uid, dest)
		}
	}
	if item.UID > 0 {
		if err := sess.selectInbox(inbox); err != nil {
			return err
		}
		return sess.moveUID(item.UID, dest)
	}
	return fmt.Errorf("mail not found in %s", inbox)
}

func (s *Service) applyRulesAfterReject(mb Mailbox, msg Message) error {
	st := s.snapshot()
	dec, ok := matchRules(st, msg)
	if !ok {
		return nil
	}
	sess, err := openIMAP(mb)
	if err != nil {
		return err
	}
	defer sess.Close()
	if err := sess.selectInbox(firstNonEmpty(mb.Inbox, "INBOX")); err != nil {
		return err
	}
	if msg.MessageID != "" {
		if uid, err := sess.searchMessageID(firstNonEmpty(mb.Inbox, "INBOX"), msg.MessageID); err == nil && uid > 0 {
			msg.UID = uid
			if err := sess.selectInbox(firstNonEmpty(mb.Inbox, "INBOX")); err != nil {
				return err
			}
		}
	}
	return s.applyRule(sess, st, mb, msg, dec)
}
