package post

import (
	"testing"

	"github.com/emersion/go-imap"
)

func TestDetectTrashMailboxPrefersSpecialUse(t *testing.T) {
	got := detectTrashMailbox([]*imap.MailboxInfo{
		{Name: "Gelöscht", Delimiter: "/"},
		{Name: "Trash", Delimiter: "/", Attributes: []string{imap.TrashAttr}},
	})
	if got != "Trash" {
		t.Fatalf("got %q", got)
	}
}

func TestDetectTrashMailboxCommonName(t *testing.T) {
	got := detectTrashMailbox([]*imap.MailboxInfo{
		{Name: "INBOX", Delimiter: "."},
		{Name: "INBOX.Trash", Delimiter: "."},
	})
	if got != "INBOX.Trash" {
		t.Fatalf("got %q", got)
	}
}

func TestConfiguredDeletePathMapsAliasToTrash(t *testing.T) {
	if got := configuredDeletePath("Gelöscht", "INBOX.Trash", "."); got != "INBOX.Trash" {
		t.Fatalf("alias: %q", got)
	}
	if got := configuredDeletePath("", "Trash", "/"); got != "Trash" {
		t.Fatalf("empty: %q", got)
	}
	if got := configuredDeletePath("Gelöscht/Wordpress", "Trash", "/"); got != "Trash/Wordpress" {
		t.Fatalf("sub: %q", got)
	}
	if got := configuredDeletePath("Archiv/Spam", "Trash", "/"); got != "Archiv/Spam" {
		t.Fatalf("custom: %q", got)
	}
	if got := configuredDeletePath("Gelöscht", "", "/"); got != "Gelöscht" {
		t.Fatalf("fallback: %q", got)
	}
}
