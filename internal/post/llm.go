package post

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"heimdall/internal/huginn"
)

const mailClassifyPrompt = `Classify this e-mail from sender, subject, body, and attachment names.
Return one JSON object only:
{"class":"receipt|intermediary|correspondence|important|review|unimportant|delete","folder":"","reason":"short mail description","confidence":0.0}

Classes:
- receipt: invoice, receipt, bill, credit note, payment confirmation
- intermediary: new inquiry or lead from an agency, broker, recruiter, marketplace
- correspondence: ongoing mail with a customer, supplier, service provider, tax advisor
- important: failed backup/sync or a warning that must not be discarded
- delete: WordPress notices, successful backup reports, disposable system mail
- unimportant: newsletter or noise
- review: unclear

Rules:
- A PDF alone is not a receipt. Use receipt only for an invoice, receipt, or payment document.
- Choose from the content even if the sender is a known customer or vendor.
- Failed backup/sync is important, never delete.
- If a training example matches sender or topic, follow that class.
- If unsure, class=review and confidence below 0.55.
- folder only for delete: Wordpress, Backup, or System.
- Fill class, reason, and confidence from this mail. Do not copy the schema text.`

// SetAnalyzer attaches HUGINN text classification. Optional.
func (s *Service) SetAnalyzer(analyze func(ctx context.Context, prompt, body string) (string, error)) {
	s.mu.Lock()
	s.analyze = analyze
	s.mu.Unlock()
}

// SetHold pauses competing document analysis while mail is classified.
func (s *Service) SetHold(hold func(bool)) {
	s.mu.Lock()
	s.hold = hold
	s.mu.Unlock()
}

func (s *Service) classifyMessage(st Settings, msg Message) Decision {
	st = normalizeSettings(st)
	heuristic := Classify(st, msg)
	if heuristic.Class == ClassReceipt && (!hasReceiptAttachment(msg) || st.SaveMailCopy) && !heuristic.Pending {
		heuristic.SaveMail = true
	}
	if heuristic.Reason == "backup-failed" {
		return s.withParty(st, msg, heuristic)
	}
	if dec, ok := matchRules(st, msg); ok {
		return dec
	}
	examples := s.loadTraining()
	if ex, ok := matchTraining(examples, msg); ok {
		return s.withParty(st, msg, DecisionFor(st, ex.Class, "trained"))
	}
	if heuristic.Class == ClassDelete && (heuristic.Reason == "wordpress" || heuristic.Reason == "backup-ok") {
		return heuristic
	}
	if llm, ok := s.classifyLLM(st, msg, examples); ok {
		if llm.Reason == "" {
			llm.Reason = "huginn"
		}
		if matchAny(haystack(msg), backupMatch) && matchAny(haystack(msg), backupFailure) {
			return DecisionFor(st, ClassImportant, "backup-failed")
		}
		if llm.Class == ClassReceipt {
			llm = receiptDecision(st, msg, firstNonEmpty(llm.Reason, "huginn"))
		}
		if llm.Class != ClassReview {
			return s.withParty(st, msg, llm)
		}
	}
	if _, ok := matchContact(s.loadContacts(), msg); ok && (heuristic.Class == ClassReview || heuristic.Class == ClassCorrespondence) {
		return s.withParty(st, msg, DecisionFor(st, ClassCorrespondence, "customer"))
	}
	return s.withParty(st, msg, heuristic)
}

func (s *Service) classifyLLM(st Settings, msg Message, examples []TrainExample) (Decision, bool) {
	s.mu.Lock()
	analyze := s.analyze
	s.mu.Unlock()
	if analyze == nil {
		return Decision{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var b strings.Builder
	b.WriteString("From: " + msg.From + "\n")
	b.WriteString("Email: " + msg.FromEmail + "\n")
	b.WriteString("Subject: " + msg.Subject + "\n")
	if c, ok := matchContact(s.loadContacts(), msg); ok {
		b.WriteString("Known counterpart: " + c.Name + "\n")
	}
	if len(msg.Attachments) > 0 {
		b.WriteString("Attachments:")
		for _, att := range msg.Attachments {
			b.WriteString(" " + att.Filename)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + mailTextForLLM(msg) + "\n")
	if picked := rankTraining(examples, msg, 6); len(picked) > 0 {
		b.WriteString("\nTraining examples from earlier corrections:\n")
		for _, ex := range picked {
			snippet := strings.TrimSpace(ex.Snippet)
			if len(snippet) > 180 {
				snippet = snippet[:180]
			}
			fmt.Fprintf(&b, "- %s | %s | %s | %s\n", ex.FromEmail, ex.Class, ex.Subject, snippet)
		}
	}
	raw, err := analyze(ctx, mailClassifyPrompt, b.String())
	if err != nil {
		s.log.Warn("mail classify llm failed", "err", err)
		return Decision{}, false
	}
	var parsed struct {
		Class      string  `json:"class"`
		Folder     string  `json:"folder"`
		Reason     string  `json:"reason"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &parsed); err != nil {
		return Decision{}, false
	}
	if !validClass(parsed.Class) {
		return Decision{}, false
	}
	if parsed.Class == ClassReview || (parsed.Confidence > 0 && parsed.Confidence < 0.55) {
		return DecisionFor(st, ClassReview, "huginn-unsure"), true
	}
	dec := DecisionFor(st, parsed.Class, firstNonEmpty(parsed.Reason, "huginn"))
	if parsed.Class == ClassDelete && strings.TrimSpace(parsed.Folder) != "" {
		dec.IMAPFolder = joinIMAP(st.Folders.Delete, sanitizeFolderPart(parsed.Folder))
	}
	return dec, true
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			return s[i : j+1]
		}
	}
	return s
}

// HuginnAnalyze adapts a HUGINN provider to mail classification.
func HuginnAnalyze(p huginn.Provider) func(ctx context.Context, prompt, body string) (string, error) {
	if p == nil {
		return nil
	}
	return func(ctx context.Context, prompt, body string) (string, error) {
		return p.AnalyzeText(ctx, huginn.TextRequest{Prompt: prompt, Body: body, MaxTokens: 96})
	}
}
