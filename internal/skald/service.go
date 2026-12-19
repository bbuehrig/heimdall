package skald

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"heimdall/internal/osopen"

	"github.com/google/uuid"
)

// Config controls SKALD runtime behaviour.
type Config struct {
	Enabled   bool
	OutputDir string // relative to watch root
	SMTP      SMTPConfig
}

// SMTPConfig enables optional e-mail send.
type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	FromName string
}

// Service is the SKALD outbound invoicing module.
type Service struct {
	cfg          Config
	store        *Store
	watchRoot    string
	log          *slog.Logger
	smtpMu       sync.RWMutex
	smtpOverride *SMTPConfig
}

func New(cfg Config, metaRoot, watchRoot string, log *slog.Logger) (*Service, error) {
	if log == nil {
		log = slog.Default()
	}
	if strings.TrimSpace(cfg.OutputDir) == "" {
		cfg.OutputDir = "Ausgangsrechnungen"
	}
	if cfg.SMTP.Port == 0 {
		cfg.SMTP.Port = 587
	}
	st, err := NewStore(metaRoot)
	if err != nil {
		return nil, err
	}
	return &Service{cfg: cfg, store: st, watchRoot: watchRoot, log: log}, nil
}

func (s *Service) Name() string { return "skald" }

func (s *Service) Enabled() bool { return s.cfg.Enabled }

func (s *Service) SMTPConfigured() bool {
	smtp := s.EffectiveSMTP()
	_, addr := NormalizeSMTPIdentity(smtp.From, smtp.FromName, smtp.User)
	return smtp.Host != "" && addr != ""
}

// SetSMTP applies the global Heimdall SMTP settings.
func (s *Service) SetSMTP(cfg SMTPConfig) {
	if cfg.Port == 0 {
		cfg.Port = 587
	}
	s.smtpMu.Lock()
	s.smtpOverride = &cfg
	s.smtpMu.Unlock()
}

// EffectiveSMTP returns the global override when set, otherwise SKALD settings or config.yaml.
func (s *Service) EffectiveSMTP() SMTPConfig {
	s.smtpMu.RLock()
	override := s.smtpOverride
	s.smtpMu.RUnlock()
	if override != nil {
		return *override
	}
	if st, err := s.store.GetSettings(); err == nil && st.SMTP != nil {
		cfg := SMTPConfig{
			Host:     strings.TrimSpace(st.SMTP.Host),
			Port:     st.SMTP.Port,
			User:     strings.TrimSpace(st.SMTP.User),
			Password: st.SMTP.Password,
			From:     strings.TrimSpace(st.SMTP.From),
		}
		if cfg.Port == 0 {
			cfg.Port = 587
		}
		return cfg
	}
	cfg := s.cfg.SMTP
	if cfg.Port == 0 {
		cfg.Port = 587
	}
	return cfg
}

func (s *Service) Store() *Store { return s.store }

func (s *Service) Config() Config { return s.cfg }

// --- Seller / Series ---

func (s *Service) GetSeller() (Seller, error) {
	v, err := s.store.GetSeller()
	if err != nil {
		return v, err
	}
	v.TaxRates, v.DefaultTaxRate = NormalizeTaxRates(v.TaxRates, v.DefaultTaxRate)
	return v, nil
}
func (s *Service) SaveSeller(v Seller) error {
	v.TaxRates, v.DefaultTaxRate = NormalizeTaxRates(v.TaxRates, v.DefaultTaxRate)
	if strings.TrimSpace(v.DefaultCurrency) == "" {
		v.DefaultCurrency = "EUR"
	}
	if strings.TrimSpace(v.PaymentMeansCode) == "" {
		v.PaymentMeansCode = "30"
	}
	return s.store.SaveSeller(v)
}
func (s *Service) GetSeries() (Series, error)             { return s.store.GetSeries() }
func (s *Service) SaveSeries(v Series) error              { return s.store.SaveSeries(v) }
func (s *Service) GetSeriesBundle() (SeriesBundle, error) { return s.store.GetSeriesBundle() }
func (s *Service) SaveSeriesBundle(v SeriesBundle) error  { return s.store.SaveSeriesBundle(v) }

func (s *Service) GetSettings() (ModuleSettings, error) {
	st, err := s.store.GetSettings()
	if err != nil {
		return st, err
	}
	if strings.TrimSpace(st.OutputDir) == "" {
		st.OutputDir = s.cfg.OutputDir
	}
	st.SMTP = nil
	return st, nil
}

func (s *Service) SaveSettings(v ModuleSettings) error {
	existing, err := s.store.GetSettings()
	if err != nil {
		return err
	}
	if strings.TrimSpace(v.OutputDir) == "" {
		v.OutputDir = existing.OutputDir
	}
	if v.SMTP == nil {
		v.SMTP = existing.SMTP
	} else {
		smtp := SMTPSettings{
			Host:     strings.TrimSpace(v.SMTP.Host),
			Port:     v.SMTP.Port,
			User:     strings.TrimSpace(v.SMTP.User),
			Password: v.SMTP.Password,
			From:     strings.TrimSpace(v.SMTP.From),
		}
		if smtp.Port == 0 {
			smtp.Port = 587
		}
		if smtp.Password == "" {
			if existing.SMTP != nil {
				smtp.Password = existing.SMTP.Password
			} else {
				smtp.Password = s.cfg.SMTP.Password
			}
		}
		v.SMTP = &smtp
	}
	return s.store.SaveSettings(v)
}

// EffectiveOutputDir is the folder under the watch root for approved PDFs/XML.
func (s *Service) EffectiveOutputDir() string {
	if st, err := s.store.GetSettings(); err == nil {
		if d := strings.TrimSpace(st.OutputDir); d != "" {
			return d
		}
	}
	if d := strings.TrimSpace(s.cfg.OutputDir); d != "" {
		return d
	}
	return "Ausgangsrechnungen"
}

// --- Customers ---

func (s *Service) ListCustomers() ([]Customer, error) { return s.store.ListCustomers() }
func (s *Service) GetCustomer(id string) (Customer, error) {
	return s.store.GetCustomer(id)
}

func (s *Service) UpsertCustomer(c Customer) (Customer, error) {
	now := time.Now().UTC()
	if c.ID == "" {
		c.ID = uuid.NewString()
		c.CreatedAt = now
	} else if existing, err := s.store.GetCustomer(c.ID); err == nil {
		c.CreatedAt = existing.CreatedAt
		if c.ExternalID == "" {
			c.ExternalID = existing.ExternalID
			c.ExternalSource = existing.ExternalSource
		}
		// Preserve extended fields when UI sends a partial customer payload.
		c = mergeCustomerExtras(existing, c)
	} else {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if strings.TrimSpace(c.CountryCode) == "" {
		c.CountryCode = "DE"
	}
	if err := validateParty(c.Name, c.Street, c.PostalCode, c.City, c.CountryCode, c.Email); err != nil {
		return c, err
	}
	if err := s.store.SaveCustomer(c); err != nil {
		return c, err
	}
	return c, nil
}

func (s *Service) DeleteCustomer(id string) error { return s.store.DeleteCustomer(id) }

// --- Articles ---

func (s *Service) ListArticles() ([]Article, error) {
	list, err := s.store.ListArticles()
	if err != nil {
		return nil, err
	}
	return s.ensureArticleSKUs(list)
}
func (s *Service) GetArticle(id string) (Article, error) {
	a, err := s.store.GetArticle(id)
	if err != nil {
		return a, err
	}
	if strings.TrimSpace(a.SKU) == "" {
		sku, err := s.nextArticleSKU(a.Kind)
		if err != nil {
			return a, err
		}
		a.SKU = sku
		a.UpdatedAt = time.Now().UTC()
		if err := s.store.SaveArticle(a); err != nil {
			return a, err
		}
	}
	return a, nil
}

func (s *Service) UpsertArticle(a Article) (Article, error) {
	now := time.Now().UTC()
	if a.ID == "" {
		a.ID = uuid.NewString()
		a.CreatedAt = now
	} else if existing, err := s.store.GetArticle(a.ID); err == nil {
		a.CreatedAt = existing.CreatedAt
		if a.ExternalID == "" {
			a.ExternalID = existing.ExternalID
			a.ExternalSource = existing.ExternalSource
		}
		if strings.TrimSpace(a.SKU) == "" {
			a.SKU = existing.SKU
		}
	} else {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	if strings.TrimSpace(a.Description) == "" {
		return a, fmt.Errorf("%w: description required", ErrValidation)
	}
	a.Unit = NormalizeUnit(a.Unit)
	if strings.TrimSpace(a.Kind) == "" && isTimeBasedUnit(a.Unit) {
		a.Kind = ArticleKindService
	} else {
		a.Kind = NormalizeArticleKind(a.Kind)
	}
	if a.Unit == "" {
		if a.Kind == ArticleKindService {
			a.Unit = "HUR"
		} else {
			a.Unit = "C62"
		}
	}
	if strings.TrimSpace(a.TaxCategory) == "" {
		a.TaxCategory = "S"
	}
	if price, err := parseDec(a.UnitPrice); err != nil {
		return a, fmt.Errorf("%w: unit_price: %v", ErrValidation, err)
	} else {
		a.UnitPrice = decStr(price)
	}
	if rate, err := parseDec(a.TaxRate); err != nil {
		return a, fmt.Errorf("%w: tax_rate: %v", ErrValidation, err)
	} else if rate.Equal(rate.Truncate(0)) {
		a.TaxRate = rate.StringFixed(0)
	} else {
		a.TaxRate = decStr(rate)
	}
	if strings.TrimSpace(a.SKU) == "" {
		sku, err := s.nextArticleSKU(a.Kind)
		if err != nil {
			return a, err
		}
		a.SKU = sku
	}
	if err := s.store.SaveArticle(a); err != nil {
		return a, err
	}
	return a, nil
}

func (s *Service) DeleteArticle(id string) error { return s.store.DeleteArticle(id) }

// --- Projects ---

func (s *Service) ListProjects() ([]ProjectBudget, error) {
	projects, err := s.store.ListProjects()
	if err != nil {
		return nil, err
	}
	return s.enrichProjects(projects)
}

func (s *Service) GetProject(id string) (ProjectBudget, error) {
	p, err := s.store.GetProject(id)
	if err != nil {
		return ProjectBudget{}, err
	}
	list, err := s.enrichProjects([]Project{p})
	if err != nil {
		return ProjectBudget{}, err
	}
	if len(list) == 0 {
		return ProjectBudget{}, ErrNotFound
	}
	return list[0], nil
}

func (s *Service) enrichProjects(projects []Project) ([]ProjectBudget, error) {
	invoices, err := s.store.ListInvoices()
	if err != nil {
		return nil, err
	}
	articles, err := s.store.ListArticles()
	if err != nil {
		return nil, err
	}
	customers, err := s.store.ListCustomers()
	if err != nil {
		return nil, err
	}
	custName := map[string]string{}
	for _, c := range customers {
		custName[c.ID] = c.Name
	}
	out := make([]ProjectBudget, 0, len(projects))
	for _, p := range projects {
		out = append(out, ComputeProjectBudget(p, invoices, articles, custName[p.CustomerID]))
	}
	return out, nil
}

func (s *Service) UpsertProject(p Project) (Project, error) {
	now := time.Now().UTC()
	if p.ID == "" {
		p.ID = uuid.NewString()
		p.CreatedAt = now
	} else if existing, err := s.store.GetProject(p.ID); err == nil {
		p.CreatedAt = existing.CreatedAt
		if p.ExternalID == "" {
			p.ExternalID = existing.ExternalID
			p.ExternalSource = existing.ExternalSource
		}
		if strings.TrimSpace(p.Members) == "" {
			p.Members = existing.Members
		}
	} else {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	p.BudgetUnit = NormalizeUnit(p.BudgetUnit)
	if p.BudgetUnit == "" {
		p.BudgetUnit = "HUR"
	}
	seen := map[string]bool{}
	ids := make([]string, 0, len(p.ArticleIDs))
	for _, id := range p.ArticleIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if _, err := s.store.GetArticle(id); err != nil {
			return p, fmt.Errorf("%w: unknown article %s", ErrValidation, id)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	p.ArticleIDs = ids
	if err := validateProject(p); err != nil {
		return p, err
	}
	if _, err := s.store.GetCustomer(p.CustomerID); err != nil {
		return p, fmt.Errorf("%w: customer: %v", ErrValidation, err)
	}
	if err := s.store.SaveProject(p); err != nil {
		return p, err
	}
	return p, nil
}

func (s *Service) DeleteProject(id string) error { return s.store.DeleteProject(id) }

// --- Invoices ---

func (s *Service) ListInvoices() ([]Invoice, error) { return s.store.ListInvoices() }
func (s *Service) GetInvoice(id string) (Invoice, error) {
	return s.store.GetInvoice(id)
}

// CreateInvoice starts a draft. Optional projectID prefills customer + article lines.
func (s *Service) CreateInvoice(customerID, projectID string) (Invoice, error) {
	seller, err := s.store.GetSeller()
	if err != nil {
		return Invoice{}, err
	}
	var proj Project
	if projectID != "" {
		proj, err = s.store.GetProject(projectID)
		if err != nil {
			return Invoice{}, err
		}
		customerID = proj.CustomerID
	}
	if _, err := s.store.GetCustomer(customerID); err != nil {
		return Invoice{}, err
	}
	now := time.Now().UTC()
	today := now.Format("2006-01-02")
	cur := seller.DefaultCurrency
	if cur == "" {
		cur = "EUR"
	}
	inv := Invoice{
		ID:           uuid.NewString(),
		Status:       StatusDraft,
		CustomerID:   customerID,
		ProjectID:    projectID,
		Lines:        []Line{},
		Currency:     cur,
		IssueDate:    today,
		DeliveryDate: today,
		CreatedAt:    now,
		UpdatedAt:    now,
		SendEmail:    boolPtr(false),
	}
	if cust, err := s.store.GetCustomer(customerID); err == nil {
		inv.BuyerReference = cust.BuyerReference
		inv.PaymentTermsDays = resolvePaymentTermsDays(proj.PaymentTermsDays, cust.PaymentTermsDays)
		inv.DueDate = dueDateFromIssue(today, inv.PaymentTermsDays)
	}
	if projectID != "" {
		inv.Subject = proj.Name
		if proj.StartDate != "" {
			inv.PeriodStart = proj.StartDate
		}
		if proj.EndDate != "" {
			inv.PeriodEnd = proj.EndDate
		}
		for _, aid := range proj.ArticleIDs {
			art, err := s.store.GetArticle(aid)
			if err != nil {
				continue
			}
			inv.Lines = append(inv.Lines, Line{
				ArticleID:   art.ID,
				Description: art.Description,
				Quantity:    "1",
				Unit:        NormalizeUnit(art.Unit),
				UnitPrice:   art.UnitPrice,
				TaxRate:     art.TaxRate,
				TaxCategory: firstNonEmpty(art.TaxCategory, "S"),
			})
		}
		if tot, err := ComputeTotals(inv.Lines); err == nil {
			inv.Totals = tot
		}
	}
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	return inv, nil
}

func (s *Service) UpdateInvoice(inv Invoice) (Invoice, error) {
	existing, err := s.store.GetInvoice(inv.ID)
	if err != nil {
		return Invoice{}, err
	}
	if existing.Immutable || existing.Status != StatusDraft {
		return Invoice{}, ErrImmutable
	}
	inv.Status = StatusDraft
	inv.Number = ""
	inv.Immutable = false
	inv.Artifacts = Artifacts{}
	inv.ApprovedAt = nil
	inv.CreatedAt = existing.CreatedAt
	inv.UpdatedAt = time.Now().UTC()
	inv.CreditOf = existing.CreditOf
	if inv.Currency == "" {
		inv.Currency = existing.Currency
	}
	// Project link: allow change on drafts; empty keeps existing unless explicitly cleared via "".
	// Client always sends project_id field.
	if inv.ProjectID != "" {
		proj, err := s.store.GetProject(inv.ProjectID)
		if err != nil {
			return Invoice{}, err
		}
		inv.CustomerID = proj.CustomerID
	}
	if inv.CustomerID == "" {
		inv.CustomerID = existing.CustomerID
	}
	if _, err := s.store.GetCustomer(inv.CustomerID); err != nil {
		return Invoice{}, err
	}
	for i := range inv.Lines {
		inv.Lines[i].Unit = NormalizeUnit(inv.Lines[i].Unit)
	}
	totals, err := ComputeTotals(inv.Lines)
	if err != nil {
		return Invoice{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	inv.Totals = totals
	applyInvoicePaymentTerms(&inv, existing)
	if inv.SendEmail == nil {
		inv.SendEmail = existing.SendEmail
	}
	inv.Replaces = existing.Replaces
	if len(inv.TimeDetails) == 0 {
		inv.TimeDetails = existing.TimeDetails
	}
	// Keep time_entry_ids on lines when the client omits them (editor strip).
	if len(existing.Lines) == len(inv.Lines) {
		for i := range inv.Lines {
			if len(inv.Lines[i].TimeEntryIDs) == 0 && len(existing.Lines[i].TimeEntryIDs) > 0 {
				inv.Lines[i].TimeEntryIDs = existing.Lines[i].TimeEntryIDs
			}
			if inv.Lines[i].ArticleID == "" {
				inv.Lines[i].ArticleID = existing.Lines[i].ArticleID
			}
		}
	}
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	_ = s.syncTimeLocks(existing.Lines, inv.Lines, inv.ID)
	return inv, nil
}

func (s *Service) DeleteInvoice(id string) error {
	if err := s.store.DeleteInvoice(id); err != nil {
		return err
	}
	_ = s.unlockTimeEntriesForInvoice(id)
	return nil
}

var allowedTransitions = map[string]map[string]bool{
	StatusApproved: {
		StatusSent:      true,
		StatusPaid:      true,
		StatusCancelled: true,
	},
	StatusSent: {
		StatusPaid:      true,
		StatusCancelled: true,
	},
	StatusPaid: {
		StatusCancelled: true,
	},
}

func (s *Service) SetStatus(id, status string) (Invoice, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return Invoice{}, err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if inv.Status == status {
		return inv, nil
	}
	if inv.Status == StatusDraft {
		return Invoice{}, fmt.Errorf("%w: approve draft first", ErrBadStatus)
	}
	ok := allowedTransitions[inv.Status][status]
	if !ok {
		return Invoice{}, fmt.Errorf("%w: %s → %s", ErrBadStatus, inv.Status, status)
	}
	// Cancelling creates a Papierkram-style `{number}-S` storno document.
	if status == StatusCancelled {
		if _, err := s.CreateStorno(id); err != nil {
			return Invoice{}, err
		}
		return s.store.GetInvoice(id)
	}
	// Workflow only — never clear freeze or rewrite artifacts.
	inv.Status = status
	inv.Immutable = true
	if status == StatusPaid && strings.TrimSpace(inv.PaidAmount) == "" {
		inv.PaidAmount = inv.Totals.Gross
	}
	if status == StatusPaid && strings.TrimSpace(inv.PaidDate) == "" {
		inv.PaidDate = time.Now().Format("2006-01-02")
	}
	inv.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	return inv, nil
}

// RecordPayment stores how much of the invoice is paid. Full payment
// (paid_amount >= gross) sets status to paid; partial keeps approved/sent.
func (s *Service) RecordPayment(id, paidAmount, paidDate string) (Invoice, error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return Invoice{}, err
	}
	switch inv.Status {
	case StatusApproved, StatusSent, StatusPaid:
		// ok
	default:
		return Invoice{}, fmt.Errorf("%w: payment only for approved invoices", ErrBadStatus)
	}
	if isStornoNumber(inv.Number) || inv.CreditOf != "" {
		return Invoice{}, fmt.Errorf("%w: cannot record payment on a storno", ErrValidation)
	}
	paid, err := parseDec(paidAmount)
	if err != nil {
		return Invoice{}, fmt.Errorf("%w: paid_amount: %v", ErrValidation, err)
	}
	if paid.IsNegative() {
		return Invoice{}, fmt.Errorf("%w: paid_amount must not be negative", ErrValidation)
	}
	gross, err := parseDec(inv.Totals.Gross)
	if err != nil {
		return Invoice{}, err
	}
	if paid.GreaterThan(gross) {
		return Invoice{}, fmt.Errorf("%w: paid_amount exceeds invoice total", ErrValidation)
	}
	date := strings.TrimSpace(paidDate)
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	inv.PaidAmount = decStr(paid)
	inv.PaidDate = date
	inv.Immutable = true
	if !gross.IsPositive() || paid.GreaterThanOrEqual(gross) {
		inv.Status = StatusPaid
	} else if inv.Status == StatusPaid {
		inv.Status = StatusApproved
	}
	inv.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	return inv, nil
}

// CreateCreditNote is the Papierkram-style storno: creates `{number}-S` and
// marks the original invoice cancelled.
func (s *Service) CreateCreditNote(originalID string) (Invoice, error) {
	return s.CreateStorno(originalID)
}

// CreateStorno creates an immutable storno invoice numbered like Papierkram
// (`R-00198-S`) with negated lines, linked via CreditOf, and cancels the original.
func (s *Service) CreateStorno(originalID string) (Invoice, error) {
	orig, err := s.store.GetInvoice(originalID)
	if err != nil {
		return Invoice{}, err
	}
	if orig.Status == StatusDraft {
		return Invoice{}, fmt.Errorf("%w: cannot cancel a draft — delete it instead", ErrValidation)
	}
	if orig.Status == StatusCancelled {
		return Invoice{}, fmt.Errorf("%w: invoice already cancelled", ErrValidation)
	}
	if isStornoNumber(orig.Number) || orig.CreditOf != "" {
		return Invoice{}, fmt.Errorf("%w: cannot cancel a storno invoice", ErrValidation)
	}
	baseNum := strings.TrimSpace(orig.Number)
	if baseNum == "" {
		return Invoice{}, fmt.Errorf("%w: invoice has no number", ErrValidation)
	}
	stornoNum := stornoNumberFor(baseNum)
	if existing, ok := s.findInvoiceByNumber(stornoNum); ok {
		if orig.Status != StatusCancelled {
			orig.Status = StatusCancelled
			orig.Immutable = true
			orig.UpdatedAt = time.Now().UTC()
			_ = s.store.SaveInvoice(orig)
		}
		return existing, nil
	}

	now := time.Now().UTC()
	today := now.Format("2006-01-02")
	lines := make([]Line, 0, len(orig.Lines))
	for _, l := range orig.Lines {
		qty, _ := parseDec(l.Quantity)
		l.Quantity = qty.Neg().String()
		lines = append(lines, l)
	}
	totals, err := ComputeTotals(lines)
	if err != nil {
		return Invoice{}, err
	}

	sellerSnap := orig.SellerSnap
	if sellerSnap == nil {
		if seller, err := s.store.GetSeller(); err == nil {
			sc := seller
			sellerSnap = &sc
		}
	}
	custSnap := orig.CustomerSnap
	if custSnap == nil {
		if cust, err := s.store.GetCustomer(orig.CustomerID); err == nil {
			cc := cust
			custSnap = &cc
		}
	}

	storno := Invoice{
		ID:             uuid.NewString(),
		Status:         StatusApproved,
		Number:         stornoNum,
		CustomerID:     orig.CustomerID,
		ProjectID:      orig.ProjectID,
		CustomerSnap:   custSnap,
		SellerSnap:     sellerSnap,
		Lines:          lines,
		Currency:       orig.Currency,
		IssueDate:      today,
		DeliveryDate:   today,
		DueDate:        today,
		PeriodStart:    orig.PeriodStart,
		PeriodEnd:      orig.PeriodEnd,
		Subject:        firstNonEmpty(orig.Subject, "Storno"),
		Greeting:       orig.Greeting,
		BuyerReference: orig.BuyerReference,
		Note:           fmt.Sprintf("Storno zu %s", baseNum),
		Kind:           "Storno",
		Totals:         totals,
		CreditOf:       orig.ID,
		SendEmail:      boolPtr(false),
		Immutable:      true,
		CreatedAt:      now,
		UpdatedAt:      now,
		ApprovedAt:     &now,
	}
	if sellerSnap != nil && custSnap != nil && len(lines) > 0 {
		if arts, err := s.renderAndWrite(storno); err == nil {
			storno.Artifacts = arts
		} else {
			s.log.Warn("skald storno PDF render failed", "number", stornoNum, "err", err)
		}
	}
	if err := s.store.SaveInvoice(storno); err != nil {
		return Invoice{}, err
	}

	orig.Status = StatusCancelled
	orig.Immutable = true
	orig.UpdatedAt = now
	if err := s.store.SaveInvoice(orig); err != nil {
		return Invoice{}, err
	}
	_ = s.unlockTimeEntriesForInvoice(orig.ID)
	s.log.Info("skald storno created", "original", baseNum, "storno", stornoNum, "id", storno.ID)
	return storno, nil
}

func stornoNumberFor(number string) string {
	number = strings.TrimSpace(number)
	if isStornoNumber(number) {
		return number
	}
	return number + "-S"
}

func isStornoNumber(number string) bool {
	n := strings.ToUpper(strings.TrimSpace(number))
	return strings.HasSuffix(n, "-S")
}

func (s *Service) findInvoiceByNumber(number string) (Invoice, bool) {
	number = strings.TrimSpace(number)
	if number == "" {
		return Invoice{}, false
	}
	list, err := s.store.ListInvoices()
	if err != nil {
		return Invoice{}, false
	}
	for _, inv := range list {
		if strings.TrimSpace(inv.Number) == number {
			return inv, true
		}
	}
	return Invoice{}, false
}

// Approve allocates a number, renders PDF/A+ZUGFeRD + XML, freezes the invoice.
func (s *Service) Approve(id string) (Invoice, error) {
	if !s.cfg.Enabled {
		return Invoice{}, ErrNotConfigured
	}
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return Invoice{}, err
	}
	if inv.Status != StatusDraft {
		return Invoice{}, fmt.Errorf("%w: only drafts can be approved", ErrBadStatus)
	}
	if len(inv.Lines) == 0 {
		return Invoice{}, fmt.Errorf("%w: at least one line required", ErrValidation)
	}
	seller, err := s.store.GetSeller()
	if err != nil {
		return Invoice{}, err
	}
	customer, err := s.store.GetCustomer(inv.CustomerID)
	if err != nil {
		return Invoice{}, err
	}
	if err := validateSeller(seller); err != nil {
		return Invoice{}, err
	}
	if err := validateParty(customer.Name, customer.Street, customer.PostalCode, customer.City, customer.CountryCode, customer.Email); err != nil {
		return Invoice{}, fmt.Errorf("%w: customer: %v", ErrValidation, err)
	}
	totals, err := ComputeTotals(inv.Lines)
	if err != nil {
		return Invoice{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	inv.Totals = totals

	now := time.Now().UTC()
	if inv.IssueDate == "" {
		inv.IssueDate = now.Format("2006-01-02")
	}
	if inv.DeliveryDate == "" {
		inv.DeliveryDate = inv.IssueDate
	}
	s.fillInvoicePaymentTerms(&inv, customer)
	year := parseYear(inv.IssueDate, now.Year())

	var number string
	if inv.CreditOf != "" {
		orig, err := s.store.GetInvoice(inv.CreditOf)
		if err != nil {
			return Invoice{}, err
		}
		base := strings.TrimSpace(orig.Number)
		if base == "" {
			return Invoice{}, fmt.Errorf("%w: original invoice has no number for storno", ErrValidation)
		}
		number = stornoNumberFor(base)
		if existing, ok := s.findInvoiceByNumber(number); ok && existing.ID != inv.ID {
			return Invoice{}, fmt.Errorf("%w: storno number %s already exists", ErrValidation, number)
		}
		inv.Kind = firstNonEmpty(inv.Kind, "Storno")
		inv.Note = firstNonEmpty(inv.Note, fmt.Sprintf("Storno zu %s", base))
	} else if inv.Replaces != "" {
		orig, err := s.store.GetInvoice(inv.Replaces)
		if err != nil {
			return Invoice{}, err
		}
		if orig.Status != StatusCancelled {
			return Invoice{}, fmt.Errorf("%w: replaced invoice is not cancelled", ErrValidation)
		}
		number, err = s.nextReplacementNumber(orig.Number)
		if err != nil {
			return Invoice{}, err
		}
		inv.Kind = firstNonEmpty(inv.Kind, "Rechnung")
		inv.Note = firstNonEmpty(inv.Note, fmt.Sprintf("Ersatz zu %s", orig.Number))
	} else {
		var err error
		number, _, err = s.store.allocateNumber(year)
		if err != nil {
			return Invoice{}, err
		}
	}
	inv.Number = number

	sellerCopy := seller
	custCopy := customer
	inv.SellerSnap = &sellerCopy
	inv.CustomerSnap = &custCopy
	if inv.BuyerReference == "" {
		inv.BuyerReference = customer.BuyerReference
	}

	s.ensureInvoiceTimeDetails(&inv)
	arts, err := s.renderAndWrite(inv)
	if err != nil {
		// roll back number allocation is hard; leave gap rather than reuse (GoBD-friendly)
		s.log.Error("skald approve render failed", "id", id, "number", number, "err", err)
		return Invoice{}, err
	}
	inv.Artifacts = arts
	inv.Status = StatusApproved
	inv.Immutable = true
	inv.ApprovedAt = &now
	inv.UpdatedAt = now
	if err := s.store.SaveInvoice(inv); err != nil {
		return Invoice{}, err
	}
	s.log.Info("skald invoice approved", "id", inv.ID, "number", inv.Number, "pdf", arts.PDF)
	return inv, nil
}

func (s *Service) ArtifactAbsPath(rel string) string {
	if rel == "" {
		return ""
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(s.watchRoot, rel)
}

// RevealInvoicePDF opens the invoice PDF in the host file manager (Finder/Explorer).
func (s *Service) RevealInvoicePDF(id string) (string, error) {
	path, _, err := s.OpenArtifact(id, "pdf")
	if err != nil {
		return "", err
	}
	if err := osopen.RevealOrOpenDir(path); err != nil {
		return "", err
	}
	return path, nil
}

func (s *Service) OpenArtifact(id, kind string) (path string, contentType string, err error) {
	inv, err := s.store.GetInvoice(id)
	if err != nil {
		return "", "", err
	}
	switch strings.ToLower(kind) {
	case "pdf", "zugferd":
		contentType = "application/pdf"
		if inv.Artifacts.PDF != "" {
			abs := s.ArtifactAbsPath(inv.Artifacts.PDF)
			if _, statErr := os.Stat(abs); statErr == nil {
				return abs, contentType, nil
			}
		}
		// CSV imports have no Papierkram PDF — materialize a visual PDF once.
		abs, err := s.ensureImportedVisualPDF(inv)
		if err != nil {
			return "", "", err
		}
		return abs, contentType, nil
	case "xml", "xrechnung":
		contentType = "application/xml"
		if inv.Artifacts.XML == "" {
			return "", "", fmt.Errorf("%w: artifact not available", ErrNotFound)
		}
		abs := s.ArtifactAbsPath(inv.Artifacts.XML)
		if _, err := os.Stat(abs); err != nil {
			return "", "", err
		}
		return abs, contentType, nil
	default:
		return "", "", fmt.Errorf("%w: unknown kind %q", ErrValidation, kind)
	}
}

// ensureImportedVisualPDF writes a visual (non-ZUGFeRD) PDF for historical imports
// and stores the path on the invoice so subsequent downloads are cheap.
func (s *Service) ensureImportedVisualPDF(inv Invoice) (string, error) {
	if inv.SellerSnap == nil || inv.CustomerSnap == nil {
		return "", fmt.Errorf("%w: missing snapshots", ErrValidation)
	}
	if len(inv.Lines) == 0 {
		return "", fmt.Errorf("%w: at least one line required", ErrValidation)
	}
	safe := invoiceArtifactBaseName(inv)
	rel := filepath.ToSlash(filepath.Join(s.EffectiveOutputDir(), "import", safe+".pdf"))
	abs := s.ArtifactAbsPath(rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	if err := renderVisualPDF(abs, inv, false, s.watchRoot); err != nil {
		return "", err
	}
	inv.Artifacts.PDF = rel
	inv.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveInvoice(inv); err != nil {
		return "", err
	}
	return abs, nil
}

func validateSeller(s Seller) error {
	if err := validateParty(s.Name, s.Street, s.PostalCode, s.City, s.CountryCode, s.Email); err != nil {
		return fmt.Errorf("%w: seller: %v", ErrValidation, err)
	}
	if strings.TrimSpace(s.IBAN) == "" {
		return fmt.Errorf("%w: seller IBAN required", ErrValidation)
	}
	if strings.TrimSpace(s.VATID) == "" {
		return fmt.Errorf("%w: seller VAT ID required", ErrValidation)
	}
	return nil
}

func validateParty(name, street, zip, city, country, email string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return fmt.Errorf("name required")
	case strings.TrimSpace(street) == "":
		return fmt.Errorf("street required")
	case strings.TrimSpace(zip) == "":
		return fmt.Errorf("postal_code required")
	case strings.TrimSpace(city) == "":
		return fmt.Errorf("city required")
	case strings.TrimSpace(country) == "":
		return fmt.Errorf("country_code required")
	case strings.TrimSpace(email) == "":
		return fmt.Errorf("email (electronic address) required for XRechnung")
	}
	return nil
}

const DefaultPaymentTermsDays = 7

func resolvePaymentTermsDays(projectDays, customerDays int) int {
	if projectDays > 0 {
		return projectDays
	}
	if customerDays > 0 {
		return customerDays
	}
	return DefaultPaymentTermsDays
}

func dueDateFromIssue(issue string, days int) string {
	if days < 0 {
		days = 0
	}
	t, err := parseDate(issue)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

func daysBetweenDates(issue, due string) int {
	a, errA := parseDate(issue)
	b, errB := parseDate(due)
	if errA != nil || errB != nil {
		return 0
	}
	days := int(b.Sub(a).Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}

func (s *Service) inheritedPaymentTermsDays(inv Invoice, customer Customer) int {
	projectDays := 0
	if inv.ProjectID != "" {
		if p, err := s.store.GetProject(inv.ProjectID); err == nil {
			projectDays = p.PaymentTermsDays
		}
	}
	return resolvePaymentTermsDays(projectDays, customer.PaymentTermsDays)
}

func applyInvoicePaymentTerms(inv *Invoice, existing Invoice) {
	if inv.PaymentTermsDays <= 0 {
		inv.PaymentTermsDays = existing.PaymentTermsDays
	}
	if inv.PaymentTermsDays > 0 && strings.TrimSpace(inv.IssueDate) != "" {
		if due := dueDateFromIssue(inv.IssueDate, inv.PaymentTermsDays); due != "" {
			inv.DueDate = due
		}
	}
}

func (s *Service) fillInvoicePaymentTerms(inv *Invoice, customer Customer) {
	if inv.PaymentTermsDays <= 0 && strings.TrimSpace(inv.DueDate) != "" {
		inv.PaymentTermsDays = daysBetweenDates(inv.IssueDate, inv.DueDate)
		return
	}
	if inv.PaymentTermsDays <= 0 {
		inv.PaymentTermsDays = s.inheritedPaymentTermsDays(*inv, customer)
	}
	if due := dueDateFromIssue(inv.IssueDate, inv.PaymentTermsDays); due != "" {
		inv.DueDate = due
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// mergeCustomerExtras keeps Papierkram extras the customer editor does not expose.
func mergeCustomerExtras(existing, incoming Customer) Customer {
	keep := func(cur, old string) string {
		if strings.TrimSpace(cur) == "" {
			return old
		}
		return cur
	}
	incoming.PhysicalStreet = keep(incoming.PhysicalStreet, existing.PhysicalStreet)
	incoming.PhysicalPostalCode = keep(incoming.PhysicalPostalCode, existing.PhysicalPostalCode)
	incoming.PhysicalCity = keep(incoming.PhysicalCity, existing.PhysicalCity)
	incoming.BankAccount = keep(incoming.BankAccount, existing.BankAccount)
	incoming.BankCode = keep(incoming.BankCode, existing.BankCode)
	incoming.SEPAMandateRef = keep(incoming.SEPAMandateRef, existing.SEPAMandateRef)
	incoming.SEPAAccepted = keep(incoming.SEPAAccepted, existing.SEPAAccepted)
	incoming.ContactSalutation = keep(incoming.ContactSalutation, existing.ContactSalutation)
	incoming.ContactTitle = keep(incoming.ContactTitle, existing.ContactTitle)
	incoming.ContactFax = keep(incoming.ContactFax, existing.ContactFax)
	incoming.ContactMobile = keep(incoming.ContactMobile, existing.ContactMobile)
	incoming.ContactSkype = keep(incoming.ContactSkype, existing.ContactSkype)
	incoming.ContactNotes = keep(incoming.ContactNotes, existing.ContactNotes)
	return incoming
}
