package post

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Service polls IMAP mailboxes and files mail onto the NAS.
type Service struct {
	metaRoot  string
	watchRoot string
	log       *slog.Logger

	mu       sync.Mutex
	settings Settings
	status   map[string]MailboxStatus
	running  bool
	analyze  func(ctx context.Context, prompt, body string) (string, error)
	contacts func() []Contact
	hold     func(bool)
}

func New(metaRoot, watchRoot string, log *slog.Logger) (*Service, error) {
	if log == nil {
		log = slog.Default()
	}
	st, err := LoadSettings(metaRoot)
	if err != nil {
		return nil, err
	}
	return &Service{
		metaRoot:  metaRoot,
		watchRoot: watchRoot,
		log:       log,
		settings:  st,
		status:    map[string]MailboxStatus{},
	}, nil
}

func (s *Service) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return PublicSettings(s.settings)
}

func (s *Service) SaveSettings(next Settings) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	merged := MergeSettings(s.settings, next)
	if err := SaveSettings(s.metaRoot, merged); err != nil {
		return Settings{}, err
	}
	s.settings = merged
	return PublicSettings(merged), nil
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Status{Enabled: s.settings.Enabled, Running: s.running, Mailboxes: []MailboxStatus{}}
	for _, mb := range s.settings.Mailboxes {
		st := s.status[mb.ID]
		st.ID = mb.ID
		st.Name = mb.Name
		out.Mailboxes = append(out.Mailboxes, st)
	}
	return out
}

func (s *Service) Journal(limit int) ([]JournalEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	all, err := s.readJournal()
	if err != nil {
		return nil, err
	}
	filtered := make([]JournalEntry, 0, len(all))
	for _, entry := range all {
		if !isRuleJournal(entry) && !isReceiptJournal(entry) {
			continue
		}
		entry.OpenURL = mailOpenURL(entry.MessageID)
		if entry.Rule == "" {
			if isReceiptJournal(entry) {
				entry.Rule = "Beleg"
			} else {
				entry.Rule = strings.TrimPrefix(strings.TrimPrefix(entry.Reason, "rule-partial:"), "rule:")
			}
		}
		filtered = append(filtered, entry)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if !filtered[i].Date.Equal(filtered[j].Date) {
			return filtered[i].Date.After(filtered[j].Date)
		}
		return filtered[i].ProcessedAt.After(filtered[j].ProcessedAt)
	})
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func (s *Service) Start(ctx context.Context) {
	go s.loop(ctx)
}

func (s *Service) loop(ctx context.Context) {
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			st := s.snapshot()
			if st.Enabled {
				if _, err := s.FetchAll(); err != nil {
					s.log.Warn("imap fetch failed", "err", err)
				}
			}
			timer.Reset(st.PollDuration())
		}
	}
}

func (s *Service) snapshot() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *Service) FetchAll() (FetchResult, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return FetchResult{}, fmt.Errorf("fetch already running")
	}
	s.running = true
	st := s.settings
	hold := s.hold
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
	if hold != nil {
		hold(true)
		defer hold(false)
	}

	res := FetchResult{}
	for _, mb := range st.Mailboxes {
		if !mb.Enabled || mb.Host == "" || mb.User == "" {
			continue
		}
		n, inbox, err := s.fetchMailbox(st, mb)
		status := MailboxStatus{ID: mb.ID, Name: mb.Name, LastFetch: time.Now().UTC(), Inbox: inbox, Processed: n}
		if err != nil {
			status.LastError = err.Error()
			res.Errors = append(res.Errors, mb.Name+": "+err.Error())
			s.log.Warn("imap mailbox fetch failed", "mailbox", mb.Name, "err", err)
		}
		s.mu.Lock()
		s.status[mb.ID] = status
		s.mu.Unlock()
		res.Processed += n
		res.Mailboxes = append(res.Mailboxes, status)
	}
	return res, nil
}

func (s *Service) fetchMailbox(st Settings, mb Mailbox) (int, int, error) {
	sess, err := openIMAP(mb)
	if err != nil {
		return 0, 0, err
	}
	defer sess.Close()

	if err := sess.ensureFolder(st.Folders.Receipts); err != nil {
		return 0, 0, fmt.Errorf("imap folder %s: %w", st.Folders.Receipts, err)
	}

	msgs, err := sess.fetchInbox(mb.Inbox)
	if err != nil {
		return 0, sess.inboxCount(mb.Inbox), err
	}
	pending := s.pendingKeys()
	rejected := s.loadSeen(s.rejectedPath())
	filed := s.loadSeen(s.filedReceiptsPath())
	known := s.knownMessages(mb.ID)
	processed := 0
	for _, msg := range msgs {
		key := messageKey(mb.ID, msg)
		if _, ok := pending[key]; ok {
			continue
		}
		if _, ok := filed[key]; ok {
			if err := sess.selectInbox(mb.Inbox); err == nil {
				if err := sess.moveUID(msg.UID, st.Folders.Receipts); err != nil {
					s.log.Warn("imap receipt rematerialize failed", "uid", msg.UID, "err", err)
				}
			}
			continue
		}
		if prev, ok := known[key]; ok && isRuleJournal(prev) {
			if prev.Action == ActionDelete || prev.Class == ClassDelete {
				folder := firstNonEmpty(prev.IMAPFolder, st.Folders.Delete)
				if dest, err := sess.resolveDeleteFolder(folder); err != nil {
					s.log.Warn("imap rule trash retry failed", "uid", msg.UID, "err", err)
				} else if err := sess.moveUIDTo(msg.UID, dest); err != nil {
					s.log.Warn("imap rule trash retry failed", "uid", msg.UID, "err", err)
				}
			} else if prev.Action == ActionFile {
				if err := sess.flagUID(msg.UID); err != nil {
					s.log.Warn("imap rule mark retry failed", "uid", msg.UID, "err", err)
				}
			}
			continue
		}
		if err := s.processOne(sess, st, mb, msg, rejected); err != nil {
			s.log.Warn("imap process failed", "mailbox", mb.Name, "uid", msg.UID, "err", err)
		} else {
			processed++
		}
	}
	return processed, sess.inboxCount(mb.Inbox), nil
}

// ApplyRules runs mail rules on the current inbox without fetching new receipt candidates.
func (s *Service) ApplyRules() (FetchResult, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return FetchResult{}, fmt.Errorf("fetch already running")
	}
	s.running = true
	st := s.settings
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	res := FetchResult{}
	for _, mb := range st.Mailboxes {
		if !mb.Enabled || mb.Host == "" || mb.User == "" {
			continue
		}
		n, inbox, err := s.applyRulesMailbox(st, mb)
		status := MailboxStatus{ID: mb.ID, Name: mb.Name, LastFetch: time.Now().UTC(), Inbox: inbox, Processed: n}
		if err != nil {
			status.LastError = err.Error()
			res.Errors = append(res.Errors, mb.Name+": "+err.Error())
			s.log.Warn("imap apply rules failed", "mailbox", mb.Name, "err", err)
		}
		s.mu.Lock()
		s.status[mb.ID] = status
		s.mu.Unlock()
		res.Processed += n
		res.Mailboxes = append(res.Mailboxes, status)
	}
	return res, nil
}

func (s *Service) applyRulesMailbox(st Settings, mb Mailbox) (int, int, error) {
	sess, err := openIMAP(mb)
	if err != nil {
		return 0, 0, err
	}
	defer sess.Close()

	if _, err := sess.resolveDeleteFolder(st.Folders.Delete); err != nil {
		return 0, 0, fmt.Errorf("imap trash folder: %w", err)
	}

	msgs, err := sess.fetchInbox(mb.Inbox)
	if err != nil {
		return 0, sess.inboxCount(mb.Inbox), err
	}
	pending := s.pendingKeys()
	filed := s.loadSeen(s.filedReceiptsPath())
	known := s.knownMessages(mb.ID)
	processed := 0
	for _, msg := range msgs {
		key := messageKey(mb.ID, msg)
		if _, ok := pending[key]; ok {
			continue
		}
		if _, ok := filed[key]; ok {
			continue
		}
		if prev, ok := known[key]; ok && isRuleJournal(prev) {
			if prev.Action == ActionDelete || prev.Class == ClassDelete {
				folder := firstNonEmpty(prev.IMAPFolder, st.Folders.Delete)
				if err := sess.selectInbox(mb.Inbox); err == nil {
					if dest, err := sess.resolveDeleteFolder(folder); err != nil {
						s.log.Warn("imap rule trash retry failed", "uid", msg.UID, "err", err)
					} else if err := sess.moveUIDTo(msg.UID, dest); err != nil {
						s.log.Warn("imap rule trash retry failed", "uid", msg.UID, "err", err)
					}
				}
			} else if prev.Action == ActionFile {
				if err := sess.selectInbox(mb.Inbox); err == nil {
					if err := sess.flagUID(msg.UID); err != nil {
						s.log.Warn("imap rule mark retry failed", "uid", msg.UID, "err", err)
					}
				}
			}
			continue
		}
		dec, ok := matchRules(st, msg)
		if !ok {
			continue
		}
		if err := sess.selectInbox(mb.Inbox); err != nil {
			return processed, sess.inboxCount(mb.Inbox), err
		}
		if err := s.applyRule(sess, st, mb, msg, dec); err != nil {
			s.log.Warn("imap rule apply failed", "mailbox", mb.Name, "uid", msg.UID, "err", err)
			continue
		}
		processed++
	}
	return processed, sess.inboxCount(mb.Inbox), nil
}

func (s *Service) processOne(sess *imapSession, st Settings, mb Mailbox, msg Message, rejected map[string]seenRecord) error {
	if dec, ok := matchRules(st, msg); ok {
		return s.applyRule(sess, st, mb, msg, dec)
	}
	key := messageKey(mb.ID, msg)
	_, wasRejected := rejected[key]
	if s.isReceiptCandidate(msg) && !wasRejected {
		entry := JournalEntry{
			ID: uuid.NewString(), MailboxID: mb.ID, Mailbox: mb.Name,
			MessageID: msg.MessageID, UID: msg.UID, From: firstNonEmpty(msg.From, msg.FromEmail),
			FromEmail: msg.FromEmail, Subject: msg.Subject, Date: msg.Date,
		}
		return s.storePending(entry, msg)
	}
	return nil
}

func (s *Service) applyRule(sess *imapSession, st Settings, mb Mailbox, msg Message, dec Decision) error {
	action := ActionOverview
	result := "overview"
	switch {
	case dec.DeleteIMAP:
		action = ActionDelete
		result = "deleted"
	case dec.SaveNAS:
		action = ActionFile
		result = "filed"
	}
	if dec.DeleteIMAP && strings.TrimSpace(dec.IMAPFolder) == "" {
		dec.IMAPFolder = firstNonEmpty(st.Folders.Delete, "Gelöscht")
	}
	entry := JournalEntry{
		ID: uuid.NewString(), MailboxID: mb.ID, Mailbox: mb.Name,
		MessageID: msg.MessageID, UID: msg.UID, From: firstNonEmpty(msg.From, msg.FromEmail),
		FromEmail: msg.FromEmail, Subject: msg.Subject, Date: msg.Date,
		Class: dec.Class, Reason: dec.Reason, IMAPFolder: dec.IMAPFolder,
		Rule:   strings.TrimPrefix(strings.TrimPrefix(dec.Reason, "rule-partial:"), "rule:"),
		Action: action, Result: result, ProcessedAt: time.Now().UTC(),
	}
	if dec.DeleteIMAP {
		dest, err := sess.resolveDeleteFolder(entry.IMAPFolder)
		if err != nil {
			entry.Error = err.Error()
			entry.Result = "error"
			_ = s.appendJournal(entry)
			return err
		}
		entry.IMAPFolder = dest
		if err := sess.moveUIDTo(msg.UID, dest); err != nil {
			entry.Error = err.Error()
			entry.Result = "error"
			_ = s.appendJournal(entry)
			return err
		}
		return s.appendJournal(entry)
	}
	if dec.SaveNAS {
		paths, err := SaveDecision(s.watchRoot, st, msg, dec)
		if err != nil {
			entry.Error = err.Error()
			entry.Result = "error"
			_ = s.appendJournal(entry)
			return err
		}
		entry.Paths = paths
		if err := sess.flagUID(msg.UID); err != nil {
			entry.Error = err.Error()
			entry.Result = "filed-unmarked"
		}
	}
	return s.appendJournal(entry)
}

func (s *Service) readJournal() ([]JournalEntry, error) {
	path := s.journalPath()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []JournalEntry{}, nil
		}
		return nil, err
	}
	defer f.Close()
	var all []JournalEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e JournalEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		all = append(all, e)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return all, nil
}

func (s *Service) journalPath() string {
	return filepath.Join(s.metaRoot, "post", "journal.jsonl")
}

func (s *Service) appendJournal(entry JournalEntry) error {
	path := s.journalPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}

func (s *Service) knownMessages(mailboxID string) map[string]JournalEntry {
	entries, err := s.readJournal()
	out := map[string]JournalEntry{}
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.MailboxID != mailboxID {
			continue
		}
		key := messageKey(mailboxID, Message{MessageID: e.MessageID, UID: e.UID})
		if prev, ok := out[key]; ok && !e.ProcessedAt.After(prev.ProcessedAt) {
			continue
		}
		out[key] = e
	}
	return out
}

func messageKey(mailboxID string, msg Message) string {
	if strings.TrimSpace(msg.MessageID) != "" {
		return mailboxID + "|" + strings.TrimSpace(msg.MessageID)
	}
	return fmt.Sprintf("%s|uid:%d", mailboxID, msg.UID)
}
