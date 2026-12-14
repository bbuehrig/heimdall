package muninn

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "modernc.org/sqlite"

	"heimdall/internal/extract"
	"heimdall/internal/storage"
	"heimdall/internal/vakt"
)

const (
	DirName   = "muninn"
	IndexName = "index.db"
	maxHits   = 200
)

// Service is MUNINN: derived full-text search index over document sidecars.
type Service struct {
	store *storage.Store
	log   *slog.Logger
	db    *sql.DB

	mu     sync.RWMutex
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func New(store *storage.Store, log *slog.Logger) (*Service, error) {
	dir := filepath.Join(store.MetaRoot(), DirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, IndexName)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, _ = db.Exec(`
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
PRAGMA temp_store=MEMORY;
PRAGMA cache_size=-65536;
PRAGMA mmap_size=268435456;
`)
	s := &Service{
		store: store,
		log:   log.With("module", "muninn"),
		db:    db,
	}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Service) Name() string { return "muninn" }

func (s *Service) Path() string {
	return filepath.Join(s.store.MetaRoot(), DirName, IndexName)
}

func (s *Service) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS docs_meta (
  doc_id TEXT PRIMARY KEY,
  updated_at TEXT NOT NULL
);
CREATE VIRTUAL TABLE IF NOT EXISTS docs_fts USING fts5(
  doc_id UNINDEXED,
  title,
  file_name,
  path,
  doc_type,
  tags,
  summary,
  extracted,
  full_text,
  tokenize = 'unicode61 remove_diacritics 2'
);
`)
	return err
}

func (s *Service) Start(ctx context.Context) error {
	ctx, s.cancel = context.WithCancel(ctx)
	if err := s.ensureFresh(ctx); err != nil {
		return err
	}
	n, _ := s.Count()
	s.log.Info("started", "indexed", n, "path", s.Path())
	return nil
}

func (s *Service) Stop(ctx context.Context) error {
	if s.cancel != nil {
		s.cancel()
	}
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		err := s.db.Close()
		s.db = nil
		return err
	}
	return nil
}

func (s *Service) Count() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM docs_meta`).Scan(&n)
	return n, err
}

func (s *Service) ensureFresh(ctx context.Context) error {
	docs, err := s.store.List()
	if err != nil {
		return err
	}
	meta, err := s.metaMap()
	if err != nil {
		return err
	}
	if len(meta) == 0 && len(docs) > 0 {
		s.log.Info("rebuilding index", "store_docs", len(docs), "indexed", 0)
		return s.Rebuild(ctx, docs)
	}
	return s.syncIncremental(ctx, docs, meta)
}

func (s *Service) metaMap() (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows, err := s.db.Query(`SELECT doc_id, updated_at FROM docs_meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var id, updated string
		if err := rows.Scan(&id, &updated); err != nil {
			return nil, err
		}
		out[id] = updated
	}
	return out, rows.Err()
}

func docUpdatedKey(doc *storage.Document) string {
	return doc.UpdatedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00")
}

// syncIncremental upserts changed/missing docs and deletes orphans.
func (s *Service) syncIncremental(ctx context.Context, docs []storage.Document, meta map[string]string) error {
	live := make(map[string]struct{}, len(docs))
	var upserts int
	for i := range docs {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		doc := &docs[i]
		live[doc.ID] = struct{}{}
		key := docUpdatedKey(doc)
		if prev, ok := meta[doc.ID]; ok && prev == key {
			continue
		}
		if err := s.Upsert(doc); err != nil {
			return err
		}
		upserts++
	}
	var deletes int
	for id := range meta {
		if _, ok := live[id]; ok {
			continue
		}
		if err := s.Delete(id); err != nil {
			return err
		}
		deletes++
	}
	if upserts > 0 || deletes > 0 {
		s.log.Info("index synced", "upserted", upserts, "deleted", deletes, "store_docs", len(docs))
	}
	return nil
}

// Rebuild replaces the FTS index from the given documents (or loads from store if nil).
func (s *Service) Rebuild(ctx context.Context, docs []storage.Document) error {
	if docs == nil {
		var err error
		docs, err = s.store.List()
		if err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM docs_fts; DELETE FROM docs_meta;`); err != nil {
		return err
	}
	for i := range docs {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := s.upsertTx(tx, &docs[i]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Service) Upsert(doc *storage.Document) error {
	if doc == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.upsertTx(tx, doc); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) upsertTx(tx *sql.Tx, doc *storage.Document) error {
	if _, err := tx.Exec(`DELETE FROM docs_fts WHERE doc_id = ?`, doc.ID); err != nil {
		return err
	}
	fields := s.indexFieldsWithBody(doc)
	if _, err := tx.Exec(`
INSERT INTO docs_fts(doc_id, title, file_name, path, doc_type, tags, summary, extracted, full_text)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.ID,
		fields.title,
		fields.fileName,
		fields.path,
		fields.docType,
		fields.tags,
		fields.summary,
		fields.extracted,
		fields.fullText,
	); err != nil {
		return err
	}
	_, err := tx.Exec(`
INSERT INTO docs_meta(doc_id, updated_at) VALUES (?, ?)
ON CONFLICT(doc_id) DO UPDATE SET updated_at = excluded.updated_at`,
		doc.ID, doc.UpdatedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00"))
	return err
}

func (s *Service) Delete(id string) error {
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM docs_fts WHERE doc_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM docs_meta WHERE doc_id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ConsumeVakt indexes ingest/update events from VAKT.
func (s *Service) ConsumeVakt(ctx context.Context, events <-chan vakt.Event) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-events:
				if !ok {
					return
				}
				if ev.Document == nil {
					continue
				}
				if err := s.Upsert(ev.Document); err != nil {
					s.log.Warn("upsert failed", "id", ev.Document.ID, "err", err)
				}
			}
		}
	}()
}

// OnDocumentUpdated indexes a document after analysis/save.
func (s *Service) OnDocumentUpdated(doc *storage.Document) {
	if doc == nil {
		return
	}
	if err := s.Upsert(doc); err != nil {
		s.log.Warn("upsert failed", "id", doc.ID, "err", err)
	}
}

type docFields struct {
	title, fileName, path, docType, tags, summary, extracted, fullText string
}

func indexFields(doc *storage.Document) docFields {
	f := docFields{
		title:    fold(doc.Title),
		fileName: fold(doc.FileName),
		path:     fold(doc.RelativePath),
		docType:  fold(doc.DocType),
		tags:     fold(strings.Join(doc.Tags, " ")),
		summary:  fold(doc.Summary),
	}
	var extracted []string
	for k, v := range doc.Extracted {
		extracted = append(extracted, fold(k), fold(v))
	}
	if doc.Analysis != nil {
		if f.title == "" {
			f.title = fold(doc.Analysis.Title)
		}
		if f.docType == "" {
			f.docType = fold(doc.Analysis.DocType)
		}
		if f.summary == "" {
			f.summary = fold(doc.Analysis.Summary)
		}
		if len(doc.Tags) == 0 && len(doc.Analysis.Tags) > 0 {
			f.tags = fold(strings.Join(doc.Analysis.Tags, " "))
		}
		for k, v := range doc.Analysis.Extracted {
			extracted = append(extracted, fold(k), fold(v))
		}
		f.fullText = fold(doc.Analysis.FullText)
	}
	f.extracted = strings.Join(extracted, " ")
	return f
}

// indexFieldsWithBody enriches FTS fields from analysis, sidecar PlainText, or
// a last-resort file extract (legacy sidecars without plain_text).
func (s *Service) indexFieldsWithBody(doc *storage.Document) docFields {
	f := indexFields(doc)
	if f.fullText != "" {
		return f
	}
	if strings.TrimSpace(doc.PlainText) != "" {
		f.fullText = fold(doc.PlainText)
		return f
	}
	abs := s.store.AbsPath(doc.RelativePath)
	_, text, err := extract.FileText(abs)
	if err == nil && text != "" {
		f.fullText = fold(text)
	}
	return f
}

func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'ä':
			b.WriteString("ae")
		case 'ö':
			b.WriteString("oe")
		case 'ü':
			b.WriteString("ue")
		case 'ß':
			b.WriteString("ss")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func escapeFTS(term string) string {
	term = strings.ReplaceAll(term, `"`, `""`)
	return `"` + term + `"`
}

type rankedID struct {
	id    string
	score int
}

// ArchivedMode filters search hits by archive flag.
type ArchivedMode int

const (
	// ArchivedExclude hides archived docs (default for normal search).
	ArchivedExclude ArchivedMode = iota
	// ArchivedOnly returns only archived docs.
	ArchivedOnly
	// ArchivedInclude returns both active and archived.
	ArchivedInclude
)

// Options controls Search behaviour.
type Options struct {
	// PathPrefix limits hits to documents under this relative folder
	// (path == prefix or path like prefix+"/…"). Empty = whole corpus.
	PathPrefix string
	// Archived filters by archive flag (default: exclude archived).
	Archived ArchivedMode
}

func normalizePathPrefix(p string) string {
	p = strings.TrimSpace(p)
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.Trim(p, "/")
	return fold(p)
}

func pathPrefixSQL() string {
	// Indexed path is folded; match exact folder file or nested children.
	return `(path = ? OR path LIKE ? || '/%')`
}

// Search runs a ranked FTS5 query (with prefix wildcards) and optional LIKE
// filters for * / ? patterns, then hydrates hits from the store.
func (s *Service) Search(q string, opts Options) (storage.SearchResult, error) {
	q = strings.TrimSpace(q)
	prefix := normalizePathPrefix(opts.PathPrefix)
	out := storage.SearchResult{Query: q, PathPrefix: prefix, Hits: []storage.SearchHit{}}
	if q == "" {
		return out, nil
	}
	tokens, tokenMode := parseSearchTokensArchived(q)
	archMode := opts.Archived
	if tokenMode != ArchivedExclude {
		archMode = tokenMode
	}
	if len(tokens) == 0 {
		return out, nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	ids, err := s.queryIDs(tokens, prefix)
	if err != nil {
		return out, err
	}

	for _, r := range ids {
		doc, err := s.store.Get(r.id)
		if err != nil || doc == nil {
			continue
		}
		if !matchArchived(doc.Archived, archMode) {
			continue
		}
		matches := matchFields(doc, tokens)
		out.Hits = append(out.Hits, storage.SearchHit{
			Document: *doc,
			Score:    r.score,
			Matches:  matches,
		})
	}
	out.Total = len(out.Hits)
	return out, nil
}

func matchArchived(archived bool, mode ArchivedMode) bool {
	switch mode {
	case ArchivedOnly:
		return archived
	case ArchivedInclude:
		return true
	default:
		return !archived
	}
}

func (s *Service) queryIDs(tokens []searchToken, pathPrefix string) ([]rankedID, error) {
	ft := ftsTokens(tokens)
	lt := likeTokens(tokens)

	if len(ft) == 0 && len(lt) == 0 {
		return nil, errEmptyQuery
	}

	// Pure LIKE / complex wildcards (no FTS terms).
	if len(ft) == 0 {
		return s.queryLikeOnly(lt, pathPrefix)
	}

	ftsQ, err := buildFTSQuery(ft)
	if err != nil {
		return nil, err
	}

	limit := maxHits
	if len(lt) > 0 {
		// Over-fetch then filter; keeps prefix/FTS path fast.
		limit = maxHits * 5
	}

	var rows *sql.Rows
	if pathPrefix == "" {
		rows, err = s.db.Query(`
SELECT doc_id,
       bm25(docs_fts, 0.0, 10.0, 8.0, 6.0, 5.0, 5.0, 3.0, 4.0, 1.0) AS rank
FROM docs_fts
WHERE docs_fts MATCH ?
ORDER BY rank
LIMIT ?`, ftsQ, limit)
	} else {
		rows, err = s.db.Query(`
SELECT doc_id,
       bm25(docs_fts, 0.0, 10.0, 8.0, 6.0, 5.0, 5.0, 3.0, 4.0, 1.0) AS rank
FROM docs_fts
WHERE docs_fts MATCH ? AND `+pathPrefixSQL()+`
ORDER BY rank
LIMIT ?`, ftsQ, pathPrefix, pathPrefix, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("fts query: %w", err)
	}
	defer rows.Close()

	var ids []rankedID
	for rows.Next() {
		var id string
		var rank float64
		if err := rows.Scan(&id, &rank); err != nil {
			return nil, err
		}
		score := int(1000 - rank*10)
		if score < 1 {
			score = 1
		}
		ids = append(ids, rankedID{id: id, score: score})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(lt) == 0 {
		if len(ids) > maxHits {
			ids = ids[:maxHits]
		}
		return ids, nil
	}
	return s.filterLike(ids, lt)
}

func (s *Service) queryLikeOnly(tokens []searchToken, pathPrefix string) ([]rankedID, error) {
	if len(tokens) == 0 {
		return nil, errEmptyQuery
	}
	// Phase 1: metadata columns only (cheap).
	ids, err := s.queryLike(tokens, pathPrefix, false, maxHits)
	if err != nil {
		return nil, err
	}
	if len(ids) >= maxHits || !likeNeedsBody(tokens) {
		return ids, nil
	}
	// Phase 2: include full_text/extracted for remaining capacity.
	return s.queryLike(tokens, pathPrefix, true, maxHits)
}

func likeNeedsBody(tokens []searchToken) bool {
	for _, tok := range tokens {
		if tok.field == "" || tok.field == "text" {
			return true
		}
	}
	return false
}

func (s *Service) queryLike(tokens []searchToken, pathPrefix string, includeBody bool, limit int) ([]rankedID, error) {
	var b strings.Builder
	args := make([]any, 0, len(tokens)*8+3)
	b.WriteString(`SELECT doc_id, 1.0 AS rank FROM docs_fts WHERE `)
	for i, tok := range tokens {
		if i > 0 {
			b.WriteString(` AND `)
		}
		pat := likePattern(tok.value)
		switch tok.field {
		case "type":
			b.WriteString(`doc_type LIKE ? ESCAPE '\'`)
			args = append(args, pat)
		case "tag":
			b.WriteString(`tags LIKE ? ESCAPE '\'`)
			args = append(args, pat)
		case "path":
			b.WriteString(`(path LIKE ? ESCAPE '\' OR file_name LIKE ? ESCAPE '\')`)
			args = append(args, pat, pat)
		default:
			if includeBody {
				b.WriteString(`(title LIKE ? ESCAPE '\' OR file_name LIKE ? ESCAPE '\' OR path LIKE ? ESCAPE '\' OR doc_type LIKE ? ESCAPE '\' OR tags LIKE ? ESCAPE '\' OR summary LIKE ? ESCAPE '\' OR extracted LIKE ? ESCAPE '\' OR full_text LIKE ? ESCAPE '\')`)
				for j := 0; j < 8; j++ {
					args = append(args, pat)
				}
			} else {
				b.WriteString(`(title LIKE ? ESCAPE '\' OR file_name LIKE ? ESCAPE '\' OR path LIKE ? ESCAPE '\' OR doc_type LIKE ? ESCAPE '\' OR tags LIKE ? ESCAPE '\' OR summary LIKE ? ESCAPE '\')`)
				for j := 0; j < 6; j++ {
					args = append(args, pat)
				}
			}
		}
	}
	if pathPrefix != "" {
		b.WriteString(` AND ` + pathPrefixSQL())
		args = append(args, pathPrefix, pathPrefix)
	}
	b.WriteString(` LIMIT ?`)
	args = append(args, limit)

	rows, err := s.db.Query(b.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("like query: %w", err)
	}
	defer rows.Close()

	var ids []rankedID
	for rows.Next() {
		var id string
		var rank float64
		if err := rows.Scan(&id, &rank); err != nil {
			return nil, err
		}
		ids = append(ids, rankedID{id: id, score: 500})
	}
	return ids, rows.Err()
}

func (s *Service) filterLike(ids []rankedID, tokens []searchToken) ([]rankedID, error) {
	if len(ids) == 0 || len(tokens) == 0 {
		return ids, nil
	}
	// Single query: doc_id IN (…) AND all LIKE predicates (avoids N×token round-trips).
	var b strings.Builder
	args := make([]any, 0, len(ids)+len(tokens)*8)
	b.WriteString(`SELECT doc_id FROM docs_fts WHERE doc_id IN (`)
	for i, r := range ids {
		if i > 0 {
			b.WriteString(`,`)
		}
		b.WriteString(`?`)
		args = append(args, r.id)
	}
	b.WriteString(`)`)
	for _, tok := range tokens {
		pat := likePattern(tok.value)
		b.WriteString(` AND `)
		switch tok.field {
		case "type":
			b.WriteString(`doc_type LIKE ? ESCAPE '\'`)
			args = append(args, pat)
		case "tag":
			b.WriteString(`tags LIKE ? ESCAPE '\'`)
			args = append(args, pat)
		case "path":
			b.WriteString(`(path LIKE ? ESCAPE '\' OR file_name LIKE ? ESCAPE '\')`)
			args = append(args, pat, pat)
		default:
			b.WriteString(`(title LIKE ? ESCAPE '\' OR file_name LIKE ? ESCAPE '\' OR path LIKE ? ESCAPE '\' OR doc_type LIKE ? ESCAPE '\' OR tags LIKE ? ESCAPE '\' OR summary LIKE ? ESCAPE '\' OR extracted LIKE ? ESCAPE '\' OR full_text LIKE ? ESCAPE '\')`)
			for j := 0; j < 8; j++ {
				args = append(args, pat)
			}
		}
	}
	rows, err := s.db.Query(b.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keep := make(map[string]struct{})
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		keep[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]rankedID, 0, len(keep))
	for _, r := range ids {
		if _, ok := keep[r.id]; ok {
			out = append(out, r)
			if len(out) >= maxHits {
				break
			}
		}
	}
	return out, nil
}
