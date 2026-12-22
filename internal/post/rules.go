package post

import (
	"strings"
)

func matchRules(st Settings, msg Message) (Decision, bool) {
	for _, rule := range st.Rules {
		if !rule.Enabled {
			continue
		}
		if ruleMatches(rule, msg) {
			return decisionFromRule(st, rule), true
		}
		if rule.ElseOverview && ruleIdentityMatches(rule, msg) {
			return Decision{
				Class: ClassReview, Reason: "rule-partial:" + rule.Name,
				IMAPFolder: st.Folders.Review,
			}, true
		}
	}
	return Decision{}, false
}

func ruleMatches(rule MailRule, msg Message) bool {
	if rule.From != "" && !fromMatches(msg, rule.From) {
		return false
	}
	if rule.Domain != "" && !domainMatches(msg, rule.Domain) {
		return false
	}
	if rule.Subject != "" && !strings.Contains(strings.ToLower(msg.Subject), strings.ToLower(rule.Subject)) {
		return false
	}
	if rule.Body != "" && !bodyMatches(msg, rule.Body) {
		return false
	}
	return rule.From != "" || rule.Domain != "" || rule.Subject != "" || rule.Body != ""
}

func bodyMatches(msg Message, want string) bool {
	want = strings.ToLower(strings.TrimSpace(want))
	if want == "" {
		return true
	}
	if strings.Contains(strings.ToLower(msg.Text), want) {
		return true
	}
	if msg.HTML != "" && strings.Contains(strings.ToLower(stripHTML(stripStyleBlocks(msg.HTML))), want) {
		return true
	}
	return false
}

func ruleIdentityMatches(rule MailRule, msg Message) bool {
	if rule.From == "" && rule.Domain == "" {
		return false
	}
	if rule.From != "" && !fromMatches(msg, rule.From) {
		return false
	}
	if rule.Domain != "" && !domainMatches(msg, rule.Domain) {
		return false
	}
	return true
}

func fromMatches(msg Message, want string) bool {
	want = strings.ToLower(strings.TrimSpace(want))
	if want == "" {
		return true
	}
	from := strings.ToLower(strings.TrimSpace(msg.FromEmail))
	if from == want || strings.Contains(from, want) {
		return true
	}
	return strings.Contains(strings.ToLower(msg.From), want)
}

func domainMatches(msg Message, want string) bool {
	want = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(want), "@"))
	got := emailDomain(msg.FromEmail)
	return got != "" && (got == want || strings.HasSuffix(got, "."+want))
}

func decisionFromRule(st Settings, rule MailRule) Decision {
	reason := "rule:" + rule.Name
	switch rule.Action {
	case ActionDelete:
		return Decision{
			Class: ClassDelete, Reason: reason,
			IMAPFolder: firstNonEmpty(st.Folders.Delete, "Gelöscht"),
			DeleteIMAP: true,
		}
	case ActionFile:
		folder := firstNonEmpty(rule.Folder, joinRel(st.Dirs.Root, sanitizeParty(rule.Name)))
		return Decision{
			Class: ClassCorrespondence, Reason: reason,
			IMAPFolder: st.Folders.Filed, SaveNAS: true, SaveMail: true,
			NASDir: folder, MailDir: folder,
		}
	default:
		return Decision{
			Class: ClassReview, Reason: reason,
			IMAPFolder: st.Folders.Review,
		}
	}
}
