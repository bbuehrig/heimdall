package post

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TrainExample is one remembered classification from the user.
type TrainExample struct {
	FromEmail string    `json:"from_email"`
	From      string    `json:"from,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	Snippet   string    `json:"snippet,omitempty"`
	Class     string    `json:"class"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) trainingPath() string {
	return filepath.Join(s.metaRoot, "post", "training.jsonl")
}

func (s *Service) loadTraining() []TrainExample {
	f, err := os.Open(s.trainingPath())
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []TrainExample
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ex TrainExample
		if err := json.Unmarshal([]byte(line), &ex); err != nil {
			continue
		}
		if validClass(ex.Class) {
			out = append(out, ex)
		}
	}
	return out
}

func (s *Service) appendTraining(ex TrainExample) error {
	path := s.trainingPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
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

func matchTraining(examples []TrainExample, msg Message) (TrainExample, bool) {
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	if from == "" {
		return TrainExample{}, false
	}
	var domainHit TrainExample
	var domainOK bool
	domain := from
	if i := strings.LastIndex(from, "@"); i >= 0 {
		domain = from[i+1:]
	}
	for i := len(examples) - 1; i >= 0; i-- {
		ex := examples[i]
		exFrom := strings.ToLower(strings.TrimSpace(ex.FromEmail))
		if exFrom == "" {
			continue
		}
		if exFrom == from {
			return ex, true
		}
		exDomain := exFrom
		if j := strings.LastIndex(exFrom, "@"); j >= 0 {
			exDomain = exFrom[j+1:]
		}
		if !domainOK && !publicMailboxDomain(domain) && (exDomain == domain || exFrom == domain) {
			domainHit, domainOK = ex, true
		}
	}
	return domainHit, domainOK
}

func snippetOf(msg Message) string {
	return mailTextForLLM(msg)
}

func mailTextForLLM(msg Message) string {
	text := strings.TrimSpace(msg.Text)
	text = stripHTML(text)
	if text == "" {
		text = strings.TrimSpace(msg.Subject)
	}
	if len(text) > 1500 {
		return text[:1500]
	}
	return text
}

func stripHTML(s string) string {
	if !strings.Contains(s, "<") || !strings.Contains(s, ">") {
		return strings.TrimSpace(s)
	}
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
			b.WriteByte(' ')
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func publicMailboxDomain(domain string) bool {
	switch strings.ToLower(strings.TrimSpace(domain)) {
	case "gmail.com", "googlemail.com", "outlook.com", "hotmail.com", "yahoo.com",
		"icloud.com", "me.com", "gmx.de", "gmx.net", "web.de", "t-online.de",
		"mail.de", "proton.me", "protonmail.com":
		return true
	}
	return false
}

func (s *Service) Train(journalID, class string) (JournalEntry, error) {
	class = strings.TrimSpace(class)
	if !validClass(class) {
		return JournalEntry{}, fmt.Errorf("unknown class")
	}
	entries, err := s.readJournal()
	if err != nil {
		return JournalEntry{}, err
	}
	var found JournalEntry
	ok := false
	for _, e := range entries {
		if e.ID == journalID {
			found = e
			ok = true
			break
		}
	}
	if !ok {
		return JournalEntry{}, fmt.Errorf("journal entry not found")
	}
	fromEmail := strings.ToLower(strings.TrimSpace(found.FromEmail))
	if fromEmail == "" {
		fromEmail = extractEmail(found.From)
	}
	if fromEmail == "" {
		fromEmail = strings.ToLower(strings.TrimSpace(found.From))
	}
	if err := s.appendTraining(TrainExample{
		FromEmail: fromEmail,
		From:      found.From,
		Subject:   found.Subject,
		Snippet:   s.snippetFromJournal(found),
		Class:     class,
		Reason:    "trained",
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		return JournalEntry{}, err
	}
	st := s.snapshot()
	dec := DecisionFor(st, class, "trained")
	found.Class = dec.Class
	found.Reason = "trained"
	found.IMAPFolder = dec.IMAPFolder
	if err := s.rewriteJournal(found); err != nil {
		return JournalEntry{}, err
	}
	return found, nil
}

func (s *Service) rewriteJournal(updated JournalEntry) error {
	entries, err := s.readJournal()
	if err != nil {
		return err
	}
	path := s.journalPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.ID == updated.ID {
			e = updated
		}
		raw, err := json.Marshal(e)
		if err != nil {
			_ = f.Close()
			return err
		}
		if _, err := f.Write(append(raw, '\n')); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Service) snippetFromJournal(entry JournalEntry) string {
	for _, rel := range entry.Paths {
		if !strings.HasSuffix(strings.ToLower(rel), ".eml") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.watchRoot, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		msg, err := ParseMessage(entry.UID, raw)
		if err != nil {
			continue
		}
		if text := mailTextForLLM(msg); text != "" {
			return text
		}
	}
	return strings.TrimSpace(entry.Subject)
}

func rankTraining(examples []TrainExample, msg Message, limit int) []TrainExample {
	if limit <= 0 || len(examples) == 0 {
		return nil
	}
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	domain := from
	if i := strings.LastIndex(from, "@"); i >= 0 {
		domain = from[i+1:]
	}
	subjectTokens := tokenSet(msg.Subject)
	type scored struct {
		ex    TrainExample
		score int
		idx   int
	}
	var ranked []scored
	for i, ex := range examples {
		score := 0
		exFrom := strings.ToLower(strings.TrimSpace(ex.FromEmail))
		if from != "" && exFrom == from {
			score += 8
		} else if domain != "" && !publicMailboxDomain(domain) && strings.HasSuffix(exFrom, "@"+domain) {
			score += 4
		}
		for tok := range tokenSet(ex.Subject + " " + ex.Snippet) {
			if _, ok := subjectTokens[tok]; ok {
				score++
			}
		}
		if score == 0 {
			score = 1 // keep recent corrections available as general examples
		}
		ranked = append(ranked, scored{ex: ex, score: score, idx: i})
	}
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if ranked[j].score > ranked[i].score || (ranked[j].score == ranked[i].score && ranked[j].idx > ranked[i].idx) {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]TrainExample, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, item.ex)
	}
	return out
}

func tokenSet(s string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, tok := range strings.Fields(strings.ToLower(s)) {
		tok = strings.Trim(tok, ".,;:!?()[]{}\"'")
		if len(tok) < 4 {
			continue
		}
		out[tok] = struct{}{}
	}
	return out
}

func extractEmail(from string) string {
	from = strings.TrimSpace(from)
	if i := strings.LastIndex(from, "<"); i >= 0 {
		rest := from[i+1:]
		if j := strings.Index(rest, ">"); j >= 0 {
			return strings.ToLower(strings.TrimSpace(rest[:j]))
		}
	}
	if strings.Contains(from, "@") {
		return strings.ToLower(from)
	}
	return ""
}
