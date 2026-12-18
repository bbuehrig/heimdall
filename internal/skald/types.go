package skald

import "time"

// Status values for outbound invoices.
const (
	StatusDraft     = "draft"
	StatusApproved  = "approved"
	StatusSent      = "sent"
	StatusPaid      = "paid"
	StatusCancelled = "cancelled"
)

// Seller is the issuing party (Absender) + document layout options.
type Seller struct {
	Name             string   `json:"name"`
	Street           string   `json:"street"`
	PostalCode       string   `json:"postal_code"`
	City             string   `json:"city"`
	CountryCode      string   `json:"country_code"` // ISO 3166-1 alpha-2
	VATID            string   `json:"vat_id"`
	TaxNumber        string   `json:"tax_number,omitempty"`
	IBAN             string   `json:"iban"`
	BIC              string   `json:"bic,omitempty"`
	Email            string   `json:"email"` // electronic address BT-34
	Phone            string   `json:"phone,omitempty"`
	ContactName      string   `json:"contact_name,omitempty"`
	Website          string   `json:"website,omitempty"`
	LogoRelPath      string   `json:"logo_rel_path,omitempty"`      // under watch root or absolute
	SignatureRelPath string   `json:"signature_rel_path,omitempty"` // Unterschrift image
	PaymentMeansCode string   `json:"payment_means_code,omitempty"`
	DefaultTaxRate   string   `json:"default_tax_rate,omitempty"`
	TaxRates         []string `json:"tax_rates,omitempty"` // e.g. 0, 7, 19 (DE)
	DefaultCurrency  string   `json:"default_currency,omitempty"`
	FooterNote       string   `json:"footer_note,omitempty"`

	// Company extras (Papierkram-style footer)
	BankName         string `json:"bank_name,omitempty"`
	AccountHolder    string `json:"account_holder,omitempty"`
	RegisterNumber   string `json:"register_number,omitempty"`
	ManagingDirector string `json:"managing_director,omitempty"`

	// Layout (document template)
	ShowSenderLine bool   `json:"show_sender_line"` // small line above recipient
	ShowLogo       bool   `json:"show_logo"`
	IntroText      string `json:"intro_text,omitempty"`
	PaymentText    string `json:"payment_text,omitempty"`
	ClosingName    string `json:"closing_name,omitempty"`
	AccentColor    string `json:"accent_color,omitempty"` // e.g. #333333
}

// Customer is a bill-to party.
type Customer struct {
	ID          string `json:"id"`
	Number      string `json:"number,omitempty"` // Kundennummer e.g. K-00035
	Name        string `json:"name"`
	Street      string `json:"street"`
	PostalCode  string `json:"postal_code"`
	City        string `json:"city"`
	CountryCode string `json:"country_code"`
	// Optional physical / visiting address (Papierkram „Haus“).
	PhysicalStreet     string `json:"physical_street,omitempty"`
	PhysicalPostalCode string `json:"physical_postal_code,omitempty"`
	PhysicalCity       string `json:"physical_city,omitempty"`
	VATID              string `json:"vat_id,omitempty"`
	Email              string `json:"email"`
	Phone              string `json:"phone,omitempty"`
	Fax                string `json:"fax,omitempty"`
	Mobile             string `json:"mobile,omitempty"`
	Website            string `json:"website,omitempty"`
	// Bank / SEPA (from Papierkram contact CSV).
	BankName       string `json:"bank_name,omitempty"`
	BankAccount    string `json:"bank_account,omitempty"`
	BankCode       string `json:"bank_code,omitempty"` // BLZ
	IBAN           string `json:"iban,omitempty"`
	BIC            string `json:"bic,omitempty"`
	SEPAMandateRef string `json:"sepa_mandate_ref,omitempty"`
	SEPAAccepted   string `json:"sepa_accepted,omitempty"` // ja/nein
	// Default recipient (Standardempfänger).
	ContactSalutation  string    `json:"contact_salutation,omitempty"`
	ContactTitle       string    `json:"contact_title,omitempty"`
	ContactFirstName   string    `json:"contact_first_name,omitempty"`
	ContactLastName    string    `json:"contact_last_name,omitempty"`
	ContactEmail       string    `json:"contact_email,omitempty"`
	ContactPhone       string    `json:"contact_phone,omitempty"`
	ContactFax         string    `json:"contact_fax,omitempty"`
	ContactMobile      string    `json:"contact_mobile,omitempty"`
	ContactSkype       string    `json:"contact_skype,omitempty"`
	ContactNotes       string    `json:"contact_notes,omitempty"`
	InvoiceEmail       string    `json:"invoice_email,omitempty"`
	InvoiceMailSubject string    `json:"invoice_mail_subject,omitempty"`
	InvoiceMailBody    string    `json:"invoice_mail_body,omitempty"`
	BuyerReference     string    `json:"buyer_reference,omitempty"`
	PaymentTermsDays   int       `json:"payment_terms_days,omitempty"`
	Notes              string    `json:"notes,omitempty"`
	ExternalID         string    `json:"external_id,omitempty"`
	ExternalSource     string    `json:"external_source,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

const (
	ArticleKindProduct = "product" // Verkaufsartikel
	ArticleKindService = "service" // Dienstleistung (typ. Stundensatz)
)

// Article is a reusable line-item template (product or service).
type Article struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind,omitempty"` // product | service (empty → product)
	SKU            string    `json:"sku,omitempty"`
	Description    string    `json:"description"`
	Unit           string    `json:"unit"` // UNECE: HUR, C62, KGM, LTR, …
	UnitPrice      string    `json:"unit_price"`
	TaxRate        string    `json:"tax_rate"`
	TaxCategory    string    `json:"tax_category,omitempty"`
	ExternalID     string    `json:"external_id,omitempty"`
	ExternalSource string    `json:"external_source,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const (
	TaskStatusOpen = "open"
	TaskStatusDone = "done"
)

// TaskSegment is one exact Start/Stop interval while a task is still open.
// Rounding is applied only when the task is completed into a TimeEntry.
type TaskSegment struct {
	StartedAt time.Time  `json:"started_at"`
	StoppedAt *time.Time `json:"stopped_at,omitempty"` // nil = currently running
}

// Task is billable work on a project, based on a service article with a custom title.
type Task struct {
	ID               string        `json:"id"`
	ProjectID        string        `json:"project_id"`
	CustomerID       string        `json:"customer_id"`
	ServiceArticleID string        `json:"service_article_id"`
	Title            string        `json:"title"`
	Status           string        `json:"status"`             // open | done
	Segments         []TaskSegment `json:"segments,omitempty"` // exact times until Fertig
	Notes            string        `json:"notes,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

// TimeEntry is a finalized, billable time record (created on task Fertig, 15-min rounded).
type TimeEntry struct {
	ID               string     `json:"id"`
	TaskID           string     `json:"task_id"`
	ProjectID        string     `json:"project_id"`
	CustomerID       string     `json:"customer_id"`
	ServiceArticleID string     `json:"service_article_id"` // rate used for invoicing
	Title            string     `json:"title,omitempty"`    // snapshot of task title
	StartedAt        time.Time  `json:"started_at"`
	StoppedAt        *time.Time `json:"stopped_at,omitempty"`
	Minutes          int        `json:"minutes"` // rounded duration
	Billable         bool       `json:"billable"`
	InvoiceID        string     `json:"invoice_id,omitempty"` // locked when set
	Notes            string     `json:"notes,omitempty"`
	ExternalID       string     `json:"external_id,omitempty"`
	ExternalSource   string     `json:"external_source,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// CompleteTaskResult is returned when Fertig creates the rounded time entry.
type CompleteTaskResult struct {
	Task      Task      `json:"task"`
	TimeEntry TimeEntry `json:"time_entry"`
}

// Project groups work for a customer with an optional quantity budget.
type Project struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	CustomerID       string    `json:"customer_id"`
	ArticleIDs       []string  `json:"article_ids"`           // at least one product/service
	BudgetQty        string    `json:"budget_qty,omitempty"`  // e.g. "40"
	BudgetUnit       string    `json:"budget_unit,omitempty"` // usually HUR (hours)
	StartDate        string    `json:"start_date,omitempty"`
	EndDate          string    `json:"end_date,omitempty"`
	PaymentTermsDays int       `json:"payment_terms_days,omitempty"` // 0 = inherit customer / default
	Members          string    `json:"members,omitempty"`            // Papierkram „Mitglieder“
	Notes            string    `json:"notes,omitempty"`
	ExternalID       string    `json:"external_id,omitempty"`
	ExternalSource   string    `json:"external_source,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ProjectBudget is a project plus live usage from linked invoices.
type ProjectBudget struct {
	Project
	CustomerName  string   `json:"customer_name,omitempty"`
	UsedQty       string   `json:"used_qty"`
	RemainingQty  string   `json:"remaining_qty"`
	UsedPct       float64  `json:"used_pct"` // 0–100+
	BudgetLabel   string   `json:"budget_label,omitempty"`
	InvoiceCount  int      `json:"invoice_count"`
	BilledNet     string   `json:"billed_net,omitempty"`
	BilledGross   string   `json:"billed_gross,omitempty"`
	ArticleLabels []string `json:"article_labels,omitempty"`
}

// Series configures sequential document numbers (invoice, article, service).
type Series struct {
	Prefix     string `json:"prefix"`
	Pattern    string `json:"pattern"`
	NextNumber int    `json:"next_number"`
	LastYear   int    `json:"last_year"`
	YearReset  bool   `json:"year_reset"`
}

// SeriesBundle is series.json: invoice fields stay top-level for compatibility;
// product/service are nested number series for articles and services.
type SeriesBundle struct {
	Prefix     string `json:"prefix"`
	Pattern    string `json:"pattern"`
	NextNumber int    `json:"next_number"`
	LastYear   int    `json:"last_year"`
	YearReset  bool   `json:"year_reset"`
	Product    Series `json:"product"`
	Service    Series `json:"service"`
}

func (b SeriesBundle) Invoice() Series {
	return Series{
		Prefix:     b.Prefix,
		Pattern:    b.Pattern,
		NextNumber: b.NextNumber,
		LastYear:   b.LastYear,
		YearReset:  b.YearReset,
	}
}

func (b *SeriesBundle) SetInvoice(s Series) {
	b.Prefix = s.Prefix
	b.Pattern = s.Pattern
	b.NextNumber = s.NextNumber
	b.LastYear = s.LastYear
	b.YearReset = s.YearReset
}

// ModuleSettings holds runtime SKALD preferences (overrides config.yaml defaults).
type ModuleSettings struct {
	// OutputDir is relative to the watch root (default: Ausgangsrechnungen).
	OutputDir string        `json:"output_dir"`
	SMTP      *SMTPSettings `json:"smtp,omitempty"`
}

// SMTPSettings is optional outbound mail. Empty host disables send.
type SMTPSettings struct {
	Host        string `json:"host"`
	Port        int    `json:"port,omitempty"`
	User        string `json:"user,omitempty"`
	Password    string `json:"password,omitempty"`
	From        string `json:"from,omitempty"`
	PasswordSet bool   `json:"password_set,omitempty"`
}

// Line is one invoice position.
type Line struct {
	ArticleID    string   `json:"article_id,omitempty"`
	Description  string   `json:"description"`
	Quantity     string   `json:"quantity"`
	Unit         string   `json:"unit"`
	UnitPrice    string   `json:"unit_price"`
	DiscountPct  string   `json:"discount_pct,omitempty"`
	TaxRate      string   `json:"tax_rate"`
	TaxCategory  string   `json:"tax_category,omitempty"`
	TimeEntryIDs []string `json:"time_entry_ids,omitempty"`
}

// TimeDetail is a frozen snapshot of a billed time entry for the PDF timesheet page.
type TimeDetail struct {
	TimeEntryID      string    `json:"time_entry_id,omitempty"`
	ServiceArticleID string    `json:"service_article_id,omitempty"`
	ServiceName      string    `json:"service_name,omitempty"`
	StartedAt        time.Time `json:"started_at"`
	StoppedAt        time.Time `json:"stopped_at"`
	Title            string    `json:"title"`
	Notes            string    `json:"notes,omitempty"`
	Minutes          int       `json:"minutes,omitempty"`
}

// TaxBucket aggregates net/tax for one rate.
type TaxBucket struct {
	TaxRate     string `json:"tax_rate"`
	TaxCategory string `json:"tax_category,omitempty"`
	Net         string `json:"net"`
	Tax         string `json:"tax"`
}

// Totals are computed invoice sums (decimal strings).
type Totals struct {
	Net        string      `json:"net"`
	Tax        string      `json:"tax"`
	Gross      string      `json:"gross"`
	TaxBuckets []TaxBucket `json:"tax_buckets,omitempty"`
}

// Artifacts paths relative to the watch root after approve.
type Artifacts struct {
	PDF string `json:"pdf,omitempty"`
	XML string `json:"xml,omitempty"`
}

// Invoice is a SKALD outbound invoice document.
type Invoice struct {
	ID               string       `json:"id"`
	Status           string       `json:"status"`
	Number           string       `json:"number,omitempty"`
	CustomerID       string       `json:"customer_id"`
	ProjectID        string       `json:"project_id,omitempty"`
	CustomerSnap     *Customer    `json:"customer_snap,omitempty"`
	SellerSnap       *Seller      `json:"seller_snap,omitempty"`
	Lines            []Line       `json:"lines"`
	TimeDetails      []TimeDetail `json:"time_details,omitempty"` // PDF page 2 (Abgerechnete Zeiten)
	Currency         string       `json:"currency"`
	IssueDate        string       `json:"issue_date,omitempty"`
	DueDate          string       `json:"due_date,omitempty"`
	PaymentTermsDays int          `json:"payment_terms_days,omitempty"`
	SendEmail        *bool        `json:"send_email,omitempty"` // nil = legacy invoice; false = do not mail
	DeliveryDate     string       `json:"delivery_date,omitempty"`
	PeriodStart      string       `json:"period_start,omitempty"` // Leistungszeitraum
	PeriodEnd        string       `json:"period_end,omitempty"`
	Subject          string       `json:"subject,omitempty"`
	Greeting         string       `json:"greeting,omitempty"`
	BuyerReference   string       `json:"buyer_reference,omitempty"`
	Note             string       `json:"note,omitempty"`
	// Import / Papierkram extras
	Kind         string          `json:"kind,omitempty"`   // Rechnung, Gutschrift, …
	Skonto       string          `json:"skonto,omitempty"` // amount as in CSV
	PaidAmount   string          `json:"paid_amount,omitempty"`
	PaidDate     string          `json:"paid_date,omitempty"`
	ReminderDate string          `json:"reminder_date,omitempty"` // Mahnungsdatum
	Dunning      []DunningNotice `json:"dunning,omitempty"`

	ServiceRef      string     `json:"service_ref,omitempty"` // Waren & Dienstleistungen / Angebot
	CustomerCountry string     `json:"customer_country,omitempty"`
	Totals          Totals     `json:"totals"`
	CreditOf        string     `json:"credit_of,omitempty"`
	Replaces        string     `json:"replaces,omitempty"` // Ersatzrechnung for cancelled invoice id
	Immutable       bool       `json:"immutable,omitempty"`
	Artifacts       Artifacts  `json:"artifacts"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ApprovedAt      *time.Time `json:"approved_at,omitempty"`
}

// Dunning stages for overdue invoices.
const (
	DunningReminder = "reminder" // Zahlungserinnerung
	DunningFirst    = "first"    // 1. Mahnung
	DunningSecond   = "second"   // 2. Mahnung
)

// DunningNotice is one issued payment reminder or formal dunning letter.
type DunningNotice struct {
	Stage     string    `json:"stage"`
	PDF       string    `json:"pdf"`
	IssueDate string    `json:"issue_date"`
	DueDate   string    `json:"due_date"` // new payment deadline on the letter
	CreatedAt time.Time `json:"created_at"`
}
