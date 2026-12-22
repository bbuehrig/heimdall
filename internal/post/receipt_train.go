package post

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ReceiptTrainExample remembers a yes/no receipt decision.
type ReceiptTrainExample struct {
	FromEmail string    `json:"from_email"`
	Subject   string    `json:"subject,omitempty"`
	Filenames []string  `json:"filenames,omitempty"`
	Receipt   bool      `json:"receipt"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) receiptTrainPath() string {
	return filepath.Join(s.metaRoot, "post", "receipt-training.jsonl")
}

func (s *Service) loadReceiptTraining() []ReceiptTrainExample {
	f, err := os.Open(s.receiptTrainPath())
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []ReceiptTrainExample
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ex ReceiptTrainExample
		if err := json.Unmarshal([]byte(line), &ex); err != nil {
			continue
		}
		out = append(out, ex)
	}
	return out
}

func (s *Service) appendReceiptTraining(msg Message, receipt bool) error {
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	if from == "" {
		return nil
	}
	var names []string
	for _, att := range msg.Attachments {
		if isDocumentAttachment(att) {
			names = append(names, att.Filename)
		}
	}
	ex := ReceiptTrainExample{
		FromEmail: from, Subject: msg.Subject, Filenames: names,
		Receipt: receipt, CreatedAt: time.Now().UTC(),
	}
	if err := os.MkdirAll(filepath.Dir(s.receiptTrainPath()), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(s.receiptTrainPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := json.Marshal(ex)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}

func (s *Service) matchReceiptTraining(msg Message) (receipt bool, other bool) {
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	if from == "" {
		return false, false
	}
	domain := emailDomain(from)
	examples := s.loadReceiptTraining()
	for i := len(examples) - 1; i >= 0; i-- {
		ex := examples[i]
		exFrom := strings.ToLower(strings.TrimSpace(ex.FromEmail))
		if exFrom == from {
			return ex.Receipt, !ex.Receipt
		}
	}
	if domain == "" || publicMailboxDomain(domain) {
		return false, false
	}
	for i := len(examples) - 1; i >= 0; i-- {
		ex := examples[i]
		if emailDomain(ex.FromEmail) == domain {
			return ex.Receipt, !ex.Receipt
		}
	}
	return false, false
}
