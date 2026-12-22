package post

import (
	"testing"

	"github.com/emersion/go-imap"
)

func TestFiledMailFlagsAreAppleMailGreen(t *testing.T) {
	got := filedMailFlags()
	want := []string{imap.FlaggedFlag, "$MailFlagBit0", "$MailFlagBit1"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i, flag := range want {
		if got[i] != flag {
			t.Fatalf("flag %d: got %v want %s", i, got[i], flag)
		}
	}
}
