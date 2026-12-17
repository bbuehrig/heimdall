package skald

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	dirName        = "skald"
	sellerFile     = "seller.json"
	seriesFile     = "series.json"
	settingsFile   = "settings.json"
	customersDir   = "customers"
	articlesDir    = "articles"
	projectsDir    = "projects"
	invoicesDir    = "invoices"
	tasksDir       = "tasks"
	timeEntriesDir = "time_entries"
)

var (
	ErrNotFound      = errors.New("skald: not found")
	ErrImmutable     = errors.New("skald: invoice is immutable")
	ErrBadStatus     = errors.New("skald: invalid status transition")
	ErrValidation    = errors.New("skald: validation failed")
	ErrNotConfigured = errors.New("skald: not configured")
)

// Store persists SKALD master data and invoices under .heimdall/skald/.
type Store struct {
	root string
	mu   sync.Mutex
}

// NewStore creates directories under metaRoot/.heimdall is already metaRoot —
// pass store.MetaRoot() so data lives at .heimdall/skald/.
func NewStore(metaRoot string) (*Store, error) {
	root := filepath.Join(metaRoot, dirName)
	for _, d := range []string{
		root,
		filepath.Join(root, customersDir),
		filepath.Join(root, articlesDir),
		filepath.Join(root, projectsDir),
		filepath.Join(root, invoicesDir),
		filepath.Join(root, tasksDir),
		filepath.Join(root, timeEntriesDir),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{root: root}
	if err := s.ensureDefaults(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Root() string { return s.root }

func (s *Store) ensureDefaults() error {
	if _, err := os.Stat(filepath.Join(s.root, sellerFile)); errors.Is(err, os.ErrNotExist) {
		seller := Seller{
			CountryCode:      "DE",
			PaymentMeansCode: "30",
			DefaultTaxRate:   "19",
			TaxRates:         append([]string(nil), DefaultDETaxRates...),
			DefaultCurrency:  "EUR",
			ShowSenderLine:   true,
			IntroText:        "wir erlauben uns, Ihnen folgende Posten in Rechnung zu stellen.",
			PaymentText:      "Bitte überweisen Sie den Rechnungsbetrag innerhalb der nächsten 30 Tage auf das unten genannte Konto.",
		}
		if err := s.SaveSeller(seller); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(s.root, seriesFile)); errors.Is(err, os.ErrNotExist) {
		if err := s.SaveSeriesBundle(defaultSeriesBundle()); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(s.root, settingsFile)); errors.Is(err, os.ErrNotExist) {
		if err := s.SaveSettings(ModuleSettings{}); err != nil {
			return err
		}
	}
	return nil
}

func writeJSONFile(path string, v any) error {
	tmp := path + ".tmp"
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return json.Unmarshal(raw, v)
}

// --- Seller / Series ---

func (s *Store) GetSeller() (Seller, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out Seller
	err := readJSON(filepath.Join(s.root, sellerFile), &out)
	return out, err
}

func (s *Store) SaveSeller(seller Seller) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSONFile(filepath.Join(s.root, sellerFile), seller)
}

func defaultSeriesBundle() SeriesBundle {
	b := SeriesBundle{
		Prefix:     "RE",
		Pattern:    "{prefix}-{yyyy}-{####}",
		NextNumber: 1,
		YearReset:  true,
		Product: Series{
			Prefix:     "ART",
			Pattern:    "{prefix}-{####}",
			NextNumber: 1,
			YearReset:  false,
		},
		Service: Series{
			Prefix:     "DL",
			Pattern:    "{prefix}-{####}",
			NextNumber: 1,
			YearReset:  false,
		},
	}
	return normalizeSeriesBundle(b)
}

func normalizeSeries(s Series, def Series) Series {
	if strings.TrimSpace(s.Prefix) == "" {
		s.Prefix = def.Prefix
	}
	if strings.TrimSpace(s.Pattern) == "" {
		s.Pattern = def.Pattern
	}
	if s.NextNumber < 1 {
		s.NextNumber = 1
	}
	return s
}

func normalizeSeriesBundle(b SeriesBundle) SeriesBundle {
	inv := normalizeSeries(b.Invoice(), Series{
		Prefix: "RE", Pattern: "{prefix}-{yyyy}-{####}", NextNumber: 1,
	})
	// YearReset: keep whatever was set (default true only for brand-new invoice series).
	if b.Prefix == "" && b.Pattern == "" && b.NextNumber == 0 && !b.YearReset {
		inv.YearReset = true
	} else {
		inv.YearReset = b.YearReset
	}
	b.SetInvoice(inv)
	b.Product = normalizeSeries(b.Product, Series{Prefix: "ART", Pattern: "{prefix}-{####}", NextNumber: 1})
	b.Service = normalizeSeries(b.Service, Series{Prefix: "DL", Pattern: "{prefix}-{####}", NextNumber: 1})
	return b
}

func (s *Store) loadSeriesBundleUnlocked() (SeriesBundle, error) {
	var out SeriesBundle
	err := readJSON(filepath.Join(s.root, seriesFile), &out)
	if err != nil {
		return out, err
	}
	return normalizeSeriesBundle(out), nil
}

func (s *Store) GetSeriesBundle() (SeriesBundle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadSeriesBundleUnlocked()
}

func (s *Store) GetSeries() (Series, error) {
	b, err := s.GetSeriesBundle()
	if err != nil {
		return Series{}, err
	}
	return b.Invoice(), nil
}

func (s *Store) SaveSeriesBundle(b SeriesBundle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b = normalizeSeriesBundle(b)
	return writeJSONFile(filepath.Join(s.root, seriesFile), b)
}

func (s *Store) SaveSeries(series Series) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.loadSeriesBundleUnlocked()
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if errors.Is(err, ErrNotFound) {
		b = defaultSeriesBundle()
	}
	b.SetInvoice(series)
	b = normalizeSeriesBundle(b)
	return writeJSONFile(filepath.Join(s.root, seriesFile), b)
}

func (s *Store) GetSettings() (ModuleSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out ModuleSettings
	err := readJSON(filepath.Join(s.root, settingsFile), &out)
	if errors.Is(err, ErrNotFound) {
		return ModuleSettings{}, nil
	}
	return out, err
}

func (s *Store) SaveSettings(settings ModuleSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := sanitizeRelOutputDir(settings.OutputDir)
	if err != nil {
		return err
	}
	settings.OutputDir = dir
	return writeJSONFile(filepath.Join(s.root, settingsFile), settings)
}

// sanitizeRelOutputDir keeps paths relative to the watch root (no abs, no ..).
func sanitizeRelOutputDir(dir string) (string, error) {
	dir = strings.TrimSpace(filepath.ToSlash(dir))
	if dir == "" {
		return "", nil
	}
	if filepath.IsAbs(dir) || strings.HasPrefix(dir, "/") || strings.Contains(dir, ":") {
		return "", fmt.Errorf("%w: output_dir must be relative to the document root", ErrValidation)
	}
	clean := pathCleanSlash(dir)
	if clean == "." || clean == "" {
		return "", nil
	}
	for _, part := range strings.Split(clean, "/") {
		if part == ".." {
			return "", fmt.Errorf("%w: output_dir must not contain ..", ErrValidation)
		}
	}
	return clean, nil
}

func pathCleanSlash(p string) string {
	p = strings.Trim(p, "/")
	parts := strings.Split(p, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "." {
			continue
		}
		out = append(out, part)
	}
	return strings.Join(out, "/")
}

// --- Customers ---

func (s *Store) ListCustomers() ([]Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.root, customersDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Customer, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var c Customer
		if err := readJSON(filepath.Join(dir, e.Name()), &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Store) GetCustomer(id string) (Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var c Customer
	err := readJSON(filepath.Join(s.root, customersDir, id+".json"), &c)
	return c, err
}

func (s *Store) SaveCustomer(c Customer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ID == "" {
		return fmt.Errorf("%w: customer id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, customersDir, c.ID+".json"), c)
}

func (s *Store) DeleteCustomer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, customersDir, id+".json")
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// --- Articles ---

func (s *Store) listArticlesUnlocked() ([]Article, error) {
	dir := filepath.Join(s.root, articlesDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Article, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var a Article
		if err := readJSON(filepath.Join(dir, e.Name()), &a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Description < out[j].Description })
	return out, nil
}

func (s *Store) ListArticles() ([]Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listArticlesUnlocked()
}

func (s *Store) GetArticle(id string) (Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var a Article
	err := readJSON(filepath.Join(s.root, articlesDir, id+".json"), &a)
	return a, err
}

func (s *Store) SaveArticle(a Article) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.ID == "" {
		return fmt.Errorf("%w: article id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, articlesDir, a.ID+".json"), a)
}

func (s *Store) DeleteArticle(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, articlesDir, id+".json")
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// --- Projects ---

func (s *Store) ListProjects() ([]Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.root, projectsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Project, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var p Project
		if err := readJSON(filepath.Join(dir, e.Name()), &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

func (s *Store) GetProject(id string) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var p Project
	err := readJSON(filepath.Join(s.root, projectsDir, id+".json"), &p)
	return p, err
}

func (s *Store) SaveProject(p Project) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID == "" {
		return fmt.Errorf("%w: project id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, projectsDir, p.ID+".json"), p)
}

func (s *Store) DeleteProject(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, projectsDir, id+".json")
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// --- Invoices ---

func (s *Store) ListInvoices() ([]Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.root, invoicesDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Invoice, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var inv Invoice
		if err := readJSON(filepath.Join(dir, e.Name()), &inv); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return invoiceSortBefore(out[i], out[j])
	})
	return out, nil
}

// invoiceSortBefore reports whether a should appear above b.
// Highest invoice number first (zero-padded Papierkram numbers + suffixes like
// R-00178-S sort correctly as plain descending strings), then newest issue date.
// Drafts without a number stay on top (newest update first).
func invoiceSortBefore(a, b Invoice) bool {
	an := strings.TrimSpace(a.Number)
	bn := strings.TrimSpace(b.Number)
	aEmpty := an == ""
	bEmpty := bn == ""
	if aEmpty != bEmpty {
		return aEmpty
	}
	if !aEmpty && an != bn {
		return an > bn
	}
	if a.IssueDate != b.IssueDate {
		return a.IssueDate > b.IssueDate
	}
	return a.UpdatedAt.After(b.UpdatedAt)
}

func (s *Store) GetInvoice(id string) (Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var inv Invoice
	err := readJSON(filepath.Join(s.root, invoicesDir, id+".json"), &inv)
	return inv, err
}

func (s *Store) SaveInvoice(inv Invoice) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if inv.ID == "" {
		return fmt.Errorf("%w: invoice id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, invoicesDir, inv.ID+".json"), inv)
}

func (s *Store) DeleteInvoice(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var inv Invoice
	path := filepath.Join(s.root, invoicesDir, id+".json")
	if err := readJSON(path, &inv); err != nil {
		return err
	}
	if inv.Immutable || inv.Status != StatusDraft {
		return ErrImmutable
	}
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// --- Tasks ---

func (s *Store) ListTasks() ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.root, tasksDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var t Task
		if err := readJSON(filepath.Join(dir, e.Name()), &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

func (s *Store) GetTask(id string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var t Task
	err := readJSON(filepath.Join(s.root, tasksDir, id+".json"), &t)
	return t, err
}

func (s *Store) SaveTask(t Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.ID == "" {
		return fmt.Errorf("%w: task id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, tasksDir, t.ID+".json"), t)
}

func (s *Store) DeleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, tasksDir, id+".json")
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// --- Time entries ---

func (s *Store) ListTimeEntries() ([]TimeEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.root, timeEntriesDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]TimeEntry, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		var te TimeEntry
		if err := readJSON(filepath.Join(dir, e.Name()), &te); err != nil {
			return nil, err
		}
		out = append(out, te)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].StartedAt.After(out[j].StartedAt)
	})
	return out, nil
}

func (s *Store) GetTimeEntry(id string) (TimeEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var te TimeEntry
	err := readJSON(filepath.Join(s.root, timeEntriesDir, id+".json"), &te)
	return te, err
}

func (s *Store) SaveTimeEntry(te TimeEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if te.ID == "" {
		return fmt.Errorf("%w: time entry id required", ErrValidation)
	}
	return writeJSONFile(filepath.Join(s.root, timeEntriesDir, te.ID+".json"), te)
}

func (s *Store) DeleteTimeEntry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, timeEntriesDir, id+".json")
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// allocateNumber allocates the next invoice number and persists the series bundle.
func (s *Store) allocateNumber(nowYear int) (string, Series, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.loadSeriesBundleUnlocked()
	if err != nil {
		return "", Series{}, err
	}
	series := b.Invoice()
	if series.YearReset && series.LastYear != 0 && series.LastYear != nowYear {
		series.NextNumber = 1
	}
	series.LastYear = nowYear
	n := series.NextNumber
	series.NextNumber = n + 1
	number := formatNumber(series, nowYear, n)
	b.SetInvoice(series)
	if err := writeJSONFile(filepath.Join(s.root, seriesFile), b); err != nil {
		return "", series, err
	}
	return number, series, nil
}

// allocateArticleSKU allocates the next product or service SKU from its series.
func (s *Store) allocateArticleSKU(kind string, nowYear int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.loadSeriesBundleUnlocked()
	if err != nil {
		return "", err
	}
	kind = NormalizeArticleKind(kind)
	var series Series
	if kind == ArticleKindProduct {
		series = b.Product
	} else {
		series = b.Service
	}
	if series.YearReset && series.LastYear != 0 && series.LastYear != nowYear {
		series.NextNumber = 1
	}
	series.LastYear = nowYear

	used := map[string]struct{}{}
	arts, err := s.listArticlesUnlocked()
	if err != nil {
		return "", err
	}
	for _, a := range arts {
		sku := strings.ToLower(strings.TrimSpace(a.SKU))
		if sku != "" {
			used[sku] = struct{}{}
		}
	}

	var sku string
	for i := 0; i < 10000; i++ {
		n := series.NextNumber
		if n < 1 {
			n = 1
		}
		candidate := formatNumber(series, nowYear, n)
		series.NextNumber = n + 1
		if _, exists := used[strings.ToLower(candidate)]; exists {
			continue
		}
		sku = candidate
		break
	}
	if sku == "" {
		return "", fmt.Errorf("%w: could not allocate article SKU", ErrValidation)
	}
	if kind == ArticleKindProduct {
		b.Product = series
	} else {
		b.Service = series
	}
	if err := writeJSONFile(filepath.Join(s.root, seriesFile), normalizeSeriesBundle(b)); err != nil {
		return "", err
	}
	return sku, nil
}
