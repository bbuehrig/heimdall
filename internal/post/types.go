package post

import "time"

const (
	ClassReceipt        = "receipt"
	ClassIntermediary   = "intermediary"
	ClassCorrespondence = "correspondence"
	ClassImportant      = "important"
	ClassReview         = "review"
	ClassUnimportant    = "unimportant"
	ClassDelete         = "delete"

	ActionFile     = "file"
	ActionDelete   = "delete"
	ActionOverview = "overview"
)

// Mailbox is one IMAP account.
type Mailbox struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	TLS      bool   `json:"tls"`
	User     string `json:"user"`
	Password string `json:"password,omitempty"`
	Inbox    string `json:"inbox,omitempty"`
	Enabled  bool   `json:"enabled"`

	PasswordSet bool `json:"password_set,omitempty"`
}

// DeleteRule files matching mail into an IMAP folder under the delete prefix.
type DeleteRule struct {
	Name     string   `json:"name"`
	Folder   string   `json:"folder"`
	Contains []string `json:"contains"`
}

// MailRule is one flexible filing, delete, or overview rule.
type MailRule struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	From         string `json:"from,omitempty"`
	Domain       string `json:"domain,omitempty"`
	Subject      string `json:"subject,omitempty"`
	Body         string `json:"body,omitempty"`
	Action       string `json:"action"`
	Folder       string `json:"folder,omitempty"`
	ElseOverview bool   `json:"else_overview"`
}

// Dirs are NAS folders relative to the watch root.
type Dirs struct {
	Root           string `json:"root"`
	Intermediary   string `json:"intermediary"`
	Correspondence string `json:"correspondence"`
	Receipts       string `json:"receipts"`
	ReceiptMails   string `json:"receipt_mails"`
	Important      string `json:"important"`
}

// Folders are IMAP destinations. Delete empty/Gelöscht/Trash maps to the
// server trash mailbox (\Trash or Bin/Papierkorb/Gelöscht).
type Folders struct {
	Filed       string `json:"filed"`
	Important   string `json:"important"`
	Review      string `json:"review"`
	Unimportant string `json:"unimportant"`
	Delete      string `json:"delete"`
	Receipts    string `json:"receipts"`
}

// BackupRules detect NAS backup notices.
type BackupRules struct {
	Match   []string `json:"match"`
	Failure []string `json:"failure"`
	Success []string `json:"success"`
}

// Settings is persisted IMAP ingest configuration.
type Settings struct {
	Enabled        bool         `json:"enabled"`
	PollEvery      string       `json:"poll_every"`
	SaveMailCopy   bool         `json:"save_mail_copy"`
	Dirs           Dirs         `json:"dirs"`
	Folders        Folders      `json:"folders"`
	Mailboxes      []Mailbox    `json:"mailboxes"`
	Intermediaries []string     `json:"intermediaries"`
	DeleteRules    []DeleteRule `json:"delete_rules"`
	Rules          []MailRule   `json:"rules"`
	Unimportant    []string     `json:"unimportant"`
	Backup         BackupRules  `json:"backup"`
}

// Attachment is one decoded MIME part.
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Message is a parsed inbox mail.
type Message struct {
	UID         uint32
	MessageID   string
	From        string
	FromEmail   string
	Subject     string
	Date        time.Time
	Text        string
	HTML        string
	Attachments []Attachment
	Raw         []byte
}

// Decision is the classification result before NAS/IMAP actions.
type Decision struct {
	Class      string
	Reason     string
	IMAPFolder string
	SaveNAS    bool
	SaveMail   bool
	SaveFiles  bool
	NASDir     string
	MailDir    string
	MailName   string
	Pending    bool
	DeleteIMAP bool
}

// JournalEntry records what happened to one mail.
type JournalEntry struct {
	ID          string    `json:"id"`
	MailboxID   string    `json:"mailbox_id"`
	Mailbox     string    `json:"mailbox"`
	MessageID   string    `json:"message_id,omitempty"`
	UID         uint32    `json:"uid"`
	From        string    `json:"from"`
	FromEmail   string    `json:"from_email,omitempty"`
	Subject     string    `json:"subject"`
	Date        time.Time `json:"date"`
	Class       string    `json:"class"`
	Reason      string    `json:"reason"`
	IMAPFolder  string    `json:"imap_folder"`
	Paths       []string  `json:"paths,omitempty"`
	Error       string    `json:"error,omitempty"`
	Pending     bool      `json:"pending,omitempty"`
	Rule        string    `json:"rule,omitempty"`
	Action      string    `json:"action,omitempty"`
	Result      string    `json:"result,omitempty"`
	OpenURL     string    `json:"open_url,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`
}

// PendingReceipt is a mail waiting for receipt confirmation.
type PendingReceipt struct {
	ID          string              `json:"id"`
	MailboxID   string              `json:"mailbox_id"`
	Mailbox     string              `json:"mailbox"`
	MessageID   string              `json:"message_id,omitempty"`
	UID         uint32              `json:"uid"`
	From        string              `json:"from"`
	FromEmail   string              `json:"from_email,omitempty"`
	Subject     string              `json:"subject"`
	Date        time.Time           `json:"date"`
	Text        string              `json:"text"`
	HTML        string              `json:"html,omitempty"`
	OpenURL     string              `json:"open_url,omitempty"`
	Attachments []PendingAttachment `json:"attachments"`
}

// PendingAttachment describes one stored receipt candidate file.
type PendingAttachment struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
}

// MailboxStatus is the last fetch result for one account.
type MailboxStatus struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LastFetch time.Time `json:"last_fetch,omitempty"`
	LastError string    `json:"last_error,omitempty"`
	Inbox     int       `json:"inbox"`
	Processed int       `json:"processed"`
}

// Status is returned by GET /api/post/status.
type Status struct {
	Enabled   bool            `json:"enabled"`
	Running   bool            `json:"running"`
	Mailboxes []MailboxStatus `json:"mailboxes"`
}

// FetchResult is returned after a manual or scheduled fetch.
type FetchResult struct {
	Processed int             `json:"processed"`
	Errors    []string        `json:"errors,omitempty"`
	Mailboxes []MailboxStatus `json:"mailboxes"`
}
