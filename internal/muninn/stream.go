package muninn

import (
	"context"
	"fmt"
	"strings"

	"heimdall/internal/storage"
)

// Small batches so wildcard scans paint hits quickly instead of one big LIKE.
const streamBodyBatch = 25

// StreamSearch runs search and calls emit with cumulative hit lists.
// Wildcard/LIKE queries scan the corpus in batches and emit as matches appear.
func (s *Service) StreamSearch(ctx context.Context, q string, opts Options, emit func(storage.SearchResult) error) error {
	q = strings.TrimSpace(q)
	prefix := normalizePathPrefix(opts.PathPrefix)
	base := storage.SearchResult{Query: q, PathPrefix: prefix, Hits: []storage.SearchHit{}}
	if q == "" {
		base.Phase = "done"
		return emit(base)
	}
	tokens, tokenMode := parseSearchTokensArchived(q)
	archMode := opts.Archived
	if tokenMode != ArchivedExclude {
		archMode = tokenMode
	}
	if len(tokens) == 0 {
		base.Phase = "done"
		return emit(base)
	}

	ft := ftsTokens(tokens)
	lt := likeTokens(tokens)
	if len(ft) == 0 && len(lt) == 0 {
		return errEmptyQuery
	}

	// Fast FTS path (optional LIKE filter): single final payload.
	if len(ft) > 0 {
		res, err := s.Search(q, opts)
		if err != nil {
			return err
		}
		res.Partial = false
		res.Phase = "done"
		return emit(res)
	}

	// Instant ack so the UI can show a live scan state.
	if err := emit(storage.SearchResult{
		Query:      q,
		PathPrefix: prefix,
		Hits:       []storage.SearchHit{},
		Total:      0,
		Partial:    true,
		Phase:      "start",
	}); err != nil {
		return err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	allIDs, err := s.listDocIDs()
	if err != nil {
		return err
	}

	seen := make(map[string]struct{}, maxHits)
	hits := make([]storage.SearchHit, 0, maxHits)
	appendHydrated := func(ids []rankedID) error {
		for _, r := range ids {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			if _, ok := seen[r.id]; ok {
				continue
			}
			if len(hits) >= maxHits {
				return nil
			}
			doc, err := s.store.Get(r.id)
			if err != nil || doc == nil {
				continue
			}
			if !matchArchived(doc.Archived, archMode) {
				continue
			}
			seen[r.id] = struct{}{}
			hits = append(hits, storage.SearchHit{
				Document: *doc,
				Score:    r.score,
				Matches:  matchFields(doc, tokens),
			})
		}
		return nil
	}

	batches := 0
	for i := 0; i < len(allIDs) && len(hits) < maxHits; i += streamBodyBatch {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		end := i + streamBodyBatch
		if end > len(allIDs) {
			end = len(allIDs)
		}
		matched, err := s.filterLikeBatch(allIDs[i:end], lt, prefix)
		if err != nil {
			return err
		}
		before := len(hits)
		if err := appendHydrated(matched); err != nil {
			return err
		}
		batches++
		grew := len(hits) > before
		// Emit when we found new hits, and periodically so the UI stays alive.
		if !grew && batches%4 != 0 && i+streamBodyBatch < len(allIDs) {
			continue
		}
		chunk := storage.SearchResult{
			Query:      q,
			PathPrefix: prefix,
			Hits:       append([]storage.SearchHit(nil), hits...),
			Total:      len(hits),
			Partial:    true,
			Phase:      "body",
		}
		if err := emit(chunk); err != nil {
			return err
		}
	}

	done := storage.SearchResult{
		Query:      q,
		PathPrefix: prefix,
		Hits:       hits,
		Total:      len(hits),
		Partial:    false,
		Phase:      "done",
	}
	return emit(done)
}

func (s *Service) listDocIDs() ([]string, error) {
	rows, err := s.db.Query(`SELECT doc_id FROM docs_meta ORDER BY doc_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Service) filterLikeBatch(ids []string, tokens []searchToken, pathPrefix string) ([]rankedID, error) {
	if len(ids) == 0 || len(tokens) == 0 {
		return nil, nil
	}
	var b strings.Builder
	args := make([]any, 0, len(ids)+len(tokens)*8+2)
	b.WriteString(`SELECT doc_id FROM docs_fts WHERE doc_id IN (`)
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('?')
		args = append(args, id)
	}
	b.WriteByte(')')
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
	if pathPrefix != "" {
		b.WriteString(` AND ` + pathPrefixSQL())
		args = append(args, pathPrefix, pathPrefix)
	}
	rows, err := s.db.Query(b.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("like batch: %w", err)
	}
	defer rows.Close()
	var out []rankedID
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, rankedID{id: id, score: 500})
	}
	return out, rows.Err()
}
