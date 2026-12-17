package skald

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"heimdall/internal/storage"
)

const maxSearchHits = 80

// Search finds SKALD entities matching q (invoices, customers, projects, articles, tasks, times).
// Muninn filter tokens type:/tag:/path:/archived: are respected; path: and archived:yes skip SKALD.
func (s *Service) Search(q string) ([]storage.SearchHit, error) {
	if s == nil || !s.Enabled() {
		return nil, nil
	}
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, nil
	}

	free, types, skip := parseSkaldQuery(q)
	if skip {
		return nil, nil
	}
	if len(free) == 0 && len(types) == 0 {
		return nil, nil
	}

	want := entitySetFromTypes(types)
	if len(types) > 0 && len(want) == 0 {
		return nil, nil
	}

	customers, err := s.store.ListCustomers()
	if err != nil {
		return nil, err
	}
	custName := map[string]string{}
	for _, c := range customers {
		custName[c.ID] = c.Name
	}

	var hits []storage.SearchHit

	if want["invoice"] {
		list, err := s.store.ListInvoices()
		if err != nil {
			return nil, err
		}
		for _, inv := range list {
			fields := map[string]string{
				"number":  inv.Number,
				"subject": inv.Subject,
				"status":  inv.Status,
				"note":    inv.Note,
				"kind":    inv.Kind,
			}
			if inv.CustomerSnap != nil {
				fields["customer"] = inv.CustomerSnap.Name
			} else if n := custName[inv.CustomerID]; n != "" {
				fields["customer"] = n
			}
			if h, ok := matchHit("invoice", inv.ID, invoiceTitle(inv), invoiceSubtitle(inv, custName), inv.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	if want["customer"] {
		for _, c := range customers {
			fields := map[string]string{
				"name":    c.Name,
				"number":  c.Number,
				"email":   c.Email,
				"city":    c.City,
				"vat_id":  c.VATID,
				"phone":   c.Phone,
				"notes":   c.Notes,
				"contact": strings.TrimSpace(c.ContactFirstName + " " + c.ContactLastName),
			}
			title := c.Name
			if c.Number != "" {
				title = c.Number + " · " + c.Name
			}
			sub := strings.TrimSpace(strings.Join([]string{c.PostalCode, c.City}, " "))
			if h, ok := matchHit("customer", c.ID, title, sub, c.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	if want["project"] {
		projects, err := s.store.ListProjects()
		if err != nil {
			return nil, err
		}
		for _, p := range projects {
			fields := map[string]string{
				"name":     p.Name,
				"notes":    p.Notes,
				"customer": custName[p.CustomerID],
				"members":  p.Members,
			}
			sub := custName[p.CustomerID]
			if h, ok := matchHit("project", p.ID, p.Name, sub, p.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	if want["article"] {
		articles, err := s.store.ListArticles()
		if err != nil {
			return nil, err
		}
		for _, a := range articles {
			fields := map[string]string{
				"sku":         a.SKU,
				"description": a.Description,
				"kind":        a.Kind,
			}
			title := a.Description
			if a.SKU != "" {
				title = a.SKU + " · " + a.Description
			}
			if h, ok := matchHit("article", a.ID, title, a.Kind, a.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	if want["task"] {
		tasks, err := s.store.ListTasks()
		if err != nil {
			return nil, err
		}
		for _, t := range tasks {
			fields := map[string]string{
				"title":    t.Title,
				"notes":    t.Notes,
				"status":   t.Status,
				"customer": custName[t.CustomerID],
			}
			if h, ok := matchHit("task", t.ID, t.Title, custName[t.CustomerID], t.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	if want["time"] {
		entries, err := s.store.ListTimeEntries()
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			fields := map[string]string{
				"title":    e.Title,
				"notes":    e.Notes,
				"customer": custName[e.CustomerID],
			}
			title := e.Title
			if title == "" {
				title = e.StartedAt.Format("2006-01-02 15:04")
			}
			sub := custName[e.CustomerID]
			if h, ok := matchHit("time", e.ID, title, sub, e.UpdatedAt, fields, free, types); ok {
				hits = append(hits, h)
			}
		}
	}

	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].UpdatedAt.After(hits[j].UpdatedAt)
	})
	if len(hits) > maxSearchHits {
		hits = hits[:maxSearchHits]
	}
	return hits, nil
}

func invoiceTitle(inv Invoice) string {
	if inv.Number != "" {
		return inv.Number
	}
	if inv.Subject != "" {
		return inv.Subject
	}
	return "Draft"
}

func invoiceSubtitle(inv Invoice, custName map[string]string) string {
	parts := []string{inv.Status}
	if inv.CustomerSnap != nil && inv.CustomerSnap.Name != "" {
		parts = append(parts, inv.CustomerSnap.Name)
	} else if n := custName[inv.CustomerID]; n != "" {
		parts = append(parts, n)
	}
	if inv.Subject != "" && inv.Number != "" {
		parts = append(parts, inv.Subject)
	}
	return strings.Join(parts, " · ")
}

func matchHit(entity, id, title, subtitle string, updated time.Time, fields map[string]string, free, types []string) (storage.SearchHit, bool) {
	if len(types) > 0 && !entityMatchesTypes(entity, types) {
		return storage.SearchHit{}, false
	}
	matched := map[string]struct{}{}
	score := 0
	for _, needle := range free {
		found := false
		for name, val := range fields {
			if fieldContains(val, needle) {
				matched[name] = struct{}{}
				score++
				found = true
			}
		}
		if fieldContains(title, needle) {
			matched["title"] = struct{}{}
			score++
			found = true
		}
		if !found {
			return storage.SearchHit{}, false
		}
	}
	if len(free) == 0 {
		// type-only query: include all of this entity kind
		score = 1
		matched["doc_type"] = struct{}{}
	}
	matchList := make([]string, 0, len(matched))
	for k := range matched {
		matchList = append(matchList, k)
	}
	sort.Strings(matchList)
	return storage.SearchHit{
		Document: storage.Document{
			ID:           "skald:" + entity + ":" + id,
			Title:        title,
			FileName:     title,
			RelativePath: skaldPath(entity, subtitle),
			DocType:      "skald_" + entity,
			UpdatedAt:    updated,
			CreatedAt:    updated,
		},
		Score:    score,
		Matches:  matchList,
		Source:   "skald",
		Entity:   entity,
		EntityID: id,
	}, true
}

func skaldPath(entity, subtitle string) string {
	base := "SKALD / " + entityLabel(entity)
	if subtitle == "" {
		return base
	}
	return base + " · " + subtitle
}

func entityLabel(entity string) string {
	switch entity {
	case "invoice":
		return "Invoice"
	case "customer":
		return "Customer"
	case "project":
		return "Project"
	case "article":
		return "Article"
	case "task":
		return "Task"
	case "time":
		return "Time"
	default:
		return entity
	}
}

func entitySetFromTypes(types []string) map[string]bool {
	all := map[string]bool{
		"invoice": true, "customer": true, "project": true,
		"article": true, "task": true, "time": true,
	}
	if len(types) == 0 {
		return all
	}
	out := map[string]bool{}
	for _, t := range types {
		for _, e := range typesToEntities(t) {
			out[e] = true
		}
	}
	return out
}

func entityMatchesTypes(entity string, types []string) bool {
	for _, t := range types {
		for _, e := range typesToEntities(t) {
			if e == entity {
				return true
			}
		}
	}
	return false
}

func typesToEntities(t string) []string {
	switch foldASCII(t) {
	case "invoice", "rechnung", "rechnungen", "gutschrift":
		return []string{"invoice"}
	case "customer", "kunde", "kunden", "contact", "kontakt":
		return []string{"customer"}
	case "project", "projekt", "projekte":
		return []string{"project"}
	case "article", "artikel", "product", "service", "dienstleistung", "item", "items":
		return []string{"article"}
	case "task", "aufgabe", "aufgaben":
		return []string{"task"}
	case "time", "zeit", "zeiten", "timesheet":
		return []string{"time"}
	default:
		return nil
	}
}

// parseSkaldQuery extracts free-text needles and type: filters.
// Returns skip=true when the query is document-scoped (path: or archived:yes).
func parseSkaldQuery(q string) (free, types []string, skip bool) {
	for _, p := range strings.Fields(q) {
		raw := strings.TrimSpace(p)
		if raw == "" {
			continue
		}
		lower := strings.ToLower(raw)
		if i := strings.IndexByte(lower, ':'); i > 0 {
			field := lower[:i]
			val := strings.TrimSpace(raw[i+1:])
			switch field {
			case "path":
				skip = true
				return nil, nil, true
			case "archived":
				switch strings.ToLower(val) {
				case "1", "yes", "true", "only":
					skip = true
					return nil, nil, true
				}
				continue
			case "tag":
				continue
			case "type":
				if val != "" {
					types = append(types, val)
				}
				continue
			}
		}
		needle := foldASCII(strings.Trim(raw, "*?"))
		if needle == "" {
			continue
		}
		free = append(free, needle)
	}
	return free, types, false
}

func fieldContains(hay, needle string) bool {
	if needle == "" {
		return false
	}
	return strings.Contains(foldASCII(hay), needle)
}

func foldASCII(s string) string {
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
			if unicode.IsSpace(r) {
				b.WriteByte(' ')
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}
