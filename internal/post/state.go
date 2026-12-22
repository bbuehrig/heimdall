package post

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type seenRecord struct {
	MailboxID string `json:"mailbox_id"`
	MessageID string `json:"message_id,omitempty"`
	UID       uint32 `json:"uid"`
}

func (s *Service) rejectedPath() string {
	return filepath.Join(s.metaRoot, "post", "rejected.jsonl")
}

func (s *Service) filedReceiptsPath() string {
	return filepath.Join(s.metaRoot, "post", "filed-receipts.jsonl")
}

func (s *Service) loadSeen(path string) map[string]seenRecord {
	out := map[string]seenRecord{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var rec seenRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}
		out[messageKey(rec.MailboxID, Message{MessageID: rec.MessageID, UID: rec.UID})] = rec
	}
	return out
}

func (s *Service) appendSeen(path string, rec seenRecord) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}

func (s *Service) pendingKeys() map[string]string {
	out := map[string]string{}
	list, err := s.Receipts()
	if err != nil {
		return out
	}
	for _, item := range list {
		out[messageKey(item.MailboxID, Message{MessageID: item.MessageID, UID: item.UID})] = item.ID
	}
	return out
}

func isRuleJournal(entry JournalEntry) bool {
	return strings.HasPrefix(entry.Reason, "rule:") || strings.HasPrefix(entry.Reason, "rule-partial:")
}

func isReceiptJournal(entry JournalEntry) bool {
	return entry.Reason == "receipt:confirmed" || entry.Action == "receipt"
}
