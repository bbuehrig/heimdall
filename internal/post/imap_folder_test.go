package post

import (
	"errors"
	"testing"
)

func TestResolveMailboxNameUsesInboxPrefix(t *testing.T) {
	got := resolveMailboxName("Heimdall/Abgelegt", ".", "INBOX.")
	if got != "INBOX.Heimdall.Abgelegt" {
		t.Fatalf("got %q", got)
	}
	again := resolveMailboxName(got, ".", "INBOX.")
	if again != got {
		t.Fatalf("idempotent: %q", again)
	}
}

func TestPersonalPrefixFromInboxChildren(t *testing.T) {
	got := personalPrefix([]string{"INBOX", "INBOX.Sent", "INBOX.Drafts"}, ".")
	if got != "INBOX." {
		t.Fatalf("got %q", got)
	}
	if personalPrefix([]string{"INBOX", "Sent", "Drafts"}, "/") != "" {
		t.Fatal("top-level folders should not force INBOX prefix")
	}
}

func TestMailboxParents(t *testing.T) {
	got := mailboxParents("INBOX.Heimdall.Loeschen.Wordpress", ".")
	want := []string{"INBOX", "INBOX.Heimdall", "INBOX.Heimdall.Loeschen", "INBOX.Heimdall.Loeschen.Wordpress"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v", got)
		}
	}
}

func TestMailboxAlreadyExistsIgnoresNonexistent(t *testing.T) {
	if mailboxAlreadyExists(errors.New("Client tried to access nonexistent namespace. (Mailbox name should probably be prefixed with: INBOX.)")) {
		t.Fatal("nonexistent must not count as exists")
	}
	if !mailboxAlreadyExists(errors.New("Mailbox already exists")) {
		t.Fatal("already exists")
	}
	if !inboxPrefixHint(errors.New("Mailbox name should probably be prefixed with: INBOX.")) {
		t.Fatal("inbox hint")
	}
}
