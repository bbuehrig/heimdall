package post

import "github.com/emersion/go-imap"

// filedMailKeyword is the IMAP keyword Heimdall sets on mail saved to the NAS.
const filedMailKeyword = "Heimdall"

// Apple Mail green flag: \Flagged plus $MailFlagBit0 and $MailFlagBit1.
const (
	appleMailFlagBit0 = "$MailFlagBit0"
	appleMailFlagBit1 = "$MailFlagBit1"
)

func filedMailFlags() []interface{} {
	return []interface{}{imap.FlaggedFlag, appleMailFlagBit0, appleMailFlagBit1}
}
