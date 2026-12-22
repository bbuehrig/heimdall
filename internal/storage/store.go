package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"heimdall/internal/extract"
)

const (
	MetaDirName     = ".heimdall"
	DocsDirName     = "docs"
	VersionsDirName = "versions"
	StateFileName   = "state.json"
)

// Store manages document sidecars and version snapshots on a watched root.
type Store struct {
	root       string
	archiveDir string // relative folder for physical archive moves, e.g. "Archiv"
	mu         sync.RWMutex
}

func New(root string) (*Store, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	s := &Store{root: abs, archiveDir: "Archiv"}
	if err := s.ensureLayout(); err != nil {
		return nil, err
	}
	return s, nil
}

// SetArchiveDir sets the relative archive folder under the store root (e.g. "Archiv").
// Empty disables physical moves (soft-flag only).
func (s *Store) SetArchiveDir(rel string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.archiveDir = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
}

// ArchiveDir returns the configured relative archive folder.
func (s *Store) ArchiveDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.archiveDir
}

func (s *Store) Root() string { return s.root }

func (s *Store) MetaRoot() string {
	return filepath.Join(s.root, MetaDirName)
}

func (s *Store) ensureLayout() error {
	dirs := []string{
		s.MetaRoot(),
		filepath.Join(s.MetaRoot(), DocsDirName),
		filepath.Join(s.MetaRoot(), VersionsDirName),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) RelPath(absPath string) (string, error) {
	abs, err := filepath.Abs(absPath)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(s.root, abs)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path %s is outside store root %s", abs, s.root)
	}
	return filepath.ToSlash(rel), nil
}

func (s *Store) AbsPath(rel string) string {
	return filepath.Join(s.root, filepath.FromSlash(rel))
}

func (s *Store) docPath(id string) string {
	return filepath.Join(s.MetaRoot(), DocsDirName, id+".json")
}

func (s *Store) versionDir(id string) string {
	return filepath.Join(s.MetaRoot(), VersionsDirName, id)
}

// HashFile returns the SHA-256 hex digest of a file.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// FindByRelPath returns a document sidecar matching relative path, if any.
func (s *Store) FindByRelPath(rel string) (*Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	docs, err := s.listUnlocked()
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)
	for i := range docs {
		if docs[i].RelativePath == rel {
			d := docs[i]
			return &d, nil
		}
	}
	return nil, nil
}

// Get loads a document by ID.
func (s *Store) Get(id string) (*Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readDocUnlocked(id)
}

func (s *Store) readDocUnlocked(id string) (*Document, error) {
	raw, err := os.ReadFile(s.docPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// Save writes a document sidecar.
func (s *Store) Save(doc *Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveUnlocked(doc)
}

func (s *Store) saveUnlocked(doc *Document) error {
	if err := s.ensureLayout(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.docPath(doc.ID) + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.docPath(doc.ID))
}

// List returns all documents, newest update first.
func (s *Store) List() ([]Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	docs, err := s.listUnlocked()
	if err != nil {
		return nil, err
	}
	sort.Slice(docs, func(i, j int) bool {
		return docs[i].UpdatedAt.After(docs[j].UpdatedAt)
	})
	return docs, nil
}

// ListActive returns non-archived documents (default Activity/Folders corpus).
func (s *Store) ListActive() ([]Document, error) {
	docs, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0, len(docs))
	for _, d := range docs {
		if !d.Archived {
			out = append(out, d)
		}
	}
	return out, nil
}

// ListArchived returns archived documents.
func (s *Store) ListArchived() ([]Document, error) {
	docs, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0)
	for _, d := range docs {
		if d.Archived {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *Store) listUnlocked() ([]Document, error) {
	dir := filepath.Join(s.MetaRoot(), DocsDirName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]Document, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		doc, err := s.readDocUnlocked(id)
		if err != nil || doc == nil {
			continue
		}
		out = append(out, *doc)
	}
	return out, nil
}

// IngestFile registers or versions a file under the store root.
// Returns the document and whether a new version was created.
func (s *Store) IngestFile(absPath string) (*Document, bool, error) {
	rel, err := s.RelPath(absPath)
	if err != nil {
		return nil, false, err
	}
	if strings.Contains(rel, MetaDirName+"/") || strings.HasPrefix(rel, MetaDirName) {
		return nil, false, fmt.Errorf("refusing to ingest meta path")
	}

	hash, size, err := HashFile(absPath)
	if err != nil {
		return nil, false, err
	}

	s.mu.Lock()
	existing, err := s.findByRelUnlocked(rel)
	if err != nil {
		s.mu.Unlock()
		return nil, false, err
	}

	now := time.Now().UTC()
	var doc *Document
	changed := false
	needExtract := false

	if existing != nil {
		if existing.CurrentHash == hash {
			needBackfill := strings.TrimSpace(existing.PlainText) == ""
			needEMLRefresh := strings.EqualFold(filepath.Ext(absPath), ".eml") && existing.PlainTextSource != "eml"
			s.mu.Unlock()
			if needBackfill || needEMLRefresh {
				if needEMLRefresh {
					existing.PlainText = ""
					existing.PlainTextSource = ""
				}
				if s.enrichPlainText(existing, absPath) {
					_ = s.Save(existing)
				}
			}
			return existing, false, nil
		}
		if err := s.snapshotUnlocked(existing, absPath, hash, size, now); err != nil {
			s.mu.Unlock()
			return nil, false, err
		}
		existing.CurrentHash = hash
		existing.SizeBytes = size
		existing.VersionCount++
		existing.UpdatedAt = now
		existing.NeedsAnalyze = true
		existing.FileName = filepath.Base(absPath)
		existing.PlainText = ""
		existing.PlainTextSource = ""
		if err := s.saveUnlocked(existing); err != nil {
			s.mu.Unlock()
			return nil, false, err
		}
		doc = existing
		changed = true
		needExtract = true
	} else if rebound := s.findByHashUnlocked(hash); rebound != nil {
		// File was moved (e.g. archive/unarchive); rebind path instead of duplicating.
		rebound.RelativePath = rel
		rebound.FileName = filepath.Base(absPath)
		rebound.SizeBytes = size
		rebound.UpdatedAt = now
		if err := s.saveUnlocked(rebound); err != nil {
			s.mu.Unlock()
			return nil, false, err
		}
		s.mu.Unlock()
		return rebound, false, nil
	} else {
		doc = &Document{
			ID:           uuid.NewString(),
			RelativePath: rel,
			FileName:     filepath.Base(absPath),
			ContentType:  detectContentType(absPath),
			CurrentHash:  hash,
			VersionCount: 1,
			SizeBytes:    size,
			CreatedAt:    now,
			UpdatedAt:    now,
			NeedsAnalyze: true,
			Extracted:    map[string]string{},
		}
		if err := s.snapshotUnlocked(doc, absPath, hash, size, now); err != nil {
			s.mu.Unlock()
			return nil, false, err
		}
		if err := s.saveUnlocked(doc); err != nil {
			s.mu.Unlock()
			return nil, false, err
		}
		changed = true
		needExtract = true
	}
	s.mu.Unlock()

	if needExtract && s.enrichPlainText(doc, absPath) {
		_ = s.Save(doc)
	}
	return doc, changed, nil
}

// enrichPlainText fills PlainText from cheap extractors (no OCR). Returns true if set.
func (s *Store) enrichPlainText(doc *Document, absPath string) bool {
	if doc == nil {
		return false
	}
	if strings.TrimSpace(doc.PlainText) != "" {
		return false
	}
	if doc.Analysis != nil && strings.TrimSpace(doc.Analysis.FullText) != "" {
		doc.PlainText = doc.Analysis.FullText
		doc.PlainTextSource = "analysis"
		return true
	}
	src, text, err := extract.FileText(absPath)
	if err != nil || strings.TrimSpace(text) == "" {
		return false
	}
	doc.PlainText = text
	doc.PlainTextSource = src
	doc.UpdatedAt = time.Now().UTC()
	return true
}

// SetPlainText stores extract/OCR body text for search reuse before/without LLM.
func (s *Store) SetPlainText(id, text, source string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocUnlocked(id)
	if err != nil {
		return err
	}
	if doc == nil {
		return fmt.Errorf("document %s not found", id)
	}
	doc.PlainText = text
	doc.PlainTextSource = source
	doc.UpdatedAt = time.Now().UTC()
	return s.saveUnlocked(doc)
}

func (s *Store) findByRelUnlocked(rel string) (*Document, error) {
	docs, err := s.listUnlocked()
	if err != nil {
		return nil, err
	}
	for i := range docs {
		if docs[i].RelativePath == rel {
			d := docs[i]
			return &d, nil
		}
	}
	return nil, nil
}

func (s *Store) findByHashUnlocked(hash string) *Document {
	if hash == "" {
		return nil
	}
	docs, err := s.listUnlocked()
	if err != nil {
		return nil
	}
	for i := range docs {
		if docs[i].CurrentHash == hash {
			d := docs[i]
			return &d
		}
	}
	return nil
}

// Archive soft-flags the document and moves the working file under archiveDir
// (when configured). Versions stay in .heimdall/versions.
func (s *Store) Archive(id string) (*Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc, err := s.readDocUnlocked(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("document not found")
	}
	if doc.Archived {
		return doc, nil
	}

	now := time.Now().UTC()
	oldRel := doc.RelativePath
	newRel := oldRel
	archRoot := s.archiveDir

	if archRoot != "" && !pathUnderPrefix(oldRel, archRoot) {
		newRel = archRoot + "/" + strings.TrimPrefix(oldRel, "/")
		oldAbs := s.AbsPath(oldRel)
		newAbs := s.AbsPath(newRel)
		if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
			return nil, fmt.Errorf("archive mkdir: %w", err)
		}
		if err := os.Rename(oldAbs, newAbs); err != nil {
			return nil, fmt.Errorf("archive move: %w", err)
		}
		doc.PreArchivePath = oldRel
		doc.RelativePath = newRel
		doc.FileName = filepath.Base(newRel)
	}

	doc.Archived = true
	doc.ArchivedAt = &now
	doc.UpdatedAt = now
	if err := s.saveUnlocked(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// Unarchive clears the archive flag and moves the file back to PreArchivePath
// when a prior move was recorded.
func (s *Store) Unarchive(id string) (*Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc, err := s.readDocUnlocked(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("document not found")
	}
	if !doc.Archived {
		return doc, nil
	}

	now := time.Now().UTC()
	if doc.PreArchivePath != "" && doc.PreArchivePath != doc.RelativePath {
		oldAbs := s.AbsPath(doc.RelativePath)
		newAbs := s.AbsPath(doc.PreArchivePath)
		if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
			return nil, fmt.Errorf("unarchive mkdir: %w", err)
		}
		if err := os.Rename(oldAbs, newAbs); err != nil {
			return nil, fmt.Errorf("unarchive move: %w", err)
		}
		doc.RelativePath = doc.PreArchivePath
		doc.FileName = filepath.Base(doc.RelativePath)
	}
	doc.Archived = false
	doc.ArchivedAt = nil
	doc.PreArchivePath = ""
	doc.UpdatedAt = now
	if err := s.saveUnlocked(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func pathUnderPrefix(rel, prefix string) bool {
	rel = filepath.ToSlash(rel)
	prefix = strings.Trim(filepath.ToSlash(prefix), "/")
	if prefix == "" {
		return false
	}
	return rel == prefix || strings.HasPrefix(rel, prefix+"/")
}

func (s *Store) snapshotUnlocked(doc *Document, absPath, hash string, size int64, at time.Time) error {
	dir := s.versionDir(doc.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ext := filepath.Ext(absPath)
	name := fmt.Sprintf("%s-%s%s", at.Format("20060102T150405Z"), hash[:12], ext)
	dst := filepath.Join(dir, name)

	// Dedup: if this hash already exists as a version file, skip copy.
	if existing := findVersionByHash(dir, hash); existing != "" {
		return nil
	}

	if err := copyFile(absPath, dst); err != nil {
		return err
	}
	_ = size
	return nil
}

func findVersionByHash(dir, hash string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	needle := "-" + hash[:12]
	for _, e := range entries {
		if strings.Contains(e.Name(), needle) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// ListVersions returns snapshot files for a document (oldest → newest).
func (s *Store) ListVersions(id string) ([]Version, error) {
	dir := s.versionDir(id)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]Version, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		fallback := info.ModTime().UTC()
		out = append(out, Version{
			FileName:  e.Name(),
			SizeBytes: info.Size(),
			CreatedAt: parseVersionCreatedAt(e.Name(), fallback),
			Hash:      extractHashFromVersionName(e.Name()),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].FileName < out[j].FileName
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	for i := range out {
		out[i].Number = i + 1
	}
	return out, nil
}

// VersionSnapshot returns the absolute path and metadata for version number (1-based).
func (s *Store) VersionSnapshot(id string, number int) (string, Version, error) {
	vers, err := s.ListVersions(id)
	if err != nil {
		return "", Version{}, err
	}
	for _, v := range vers {
		if v.Number == number {
			return filepath.Join(s.versionDir(id), v.FileName), v, nil
		}
	}
	return "", Version{}, fmt.Errorf("version not found")
}

// RestoreVersion copies snapshot number onto the working file and re-ingests it.
func (s *Store) RestoreVersion(id string, number int) (*Document, error) {
	snap, _, err := s.VersionSnapshot(id, number)
	if err != nil {
		return nil, err
	}
	doc, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("document not found")
	}
	working := s.AbsPath(doc.RelativePath)
	if err := copyFile(snap, working); err != nil {
		return nil, err
	}
	out, _, err := s.IngestFile(working)
	return out, err
}

func extractHashFromVersionName(name string) string {
	// 20060102T150405Z-<12hex>.ext
	base := strings.TrimSuffix(name, filepath.Ext(name))
	parts := strings.Split(base, "-")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}

func parseVersionCreatedAt(name string, fallback time.Time) time.Time {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	idx := strings.LastIndex(base, "-")
	if idx <= 0 {
		return fallback
	}
	t, err := time.Parse("20060102T150405Z", base[:idx])
	if err != nil {
		return fallback
	}
	return t.UTC()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func detectContentType(path string) string {
	return ContentTypeForPath(path)
}

// ApplyAnalysis merges HUGINN results into the document sidecar.
func (s *Store) ApplyAnalysis(id string, result *AnalysisResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc, err := s.readDocUnlocked(id)
	if err != nil {
		return err
	}
	if doc == nil {
		return fmt.Errorf("document %s not found", id)
	}
	doc.Analysis = result
	doc.NeedsAnalyze = result != nil && result.Error != ""
	if result != nil && result.Error == "" {
		doc.NeedsAnalyze = false
		if result.DocType != "" {
			doc.DocType = result.DocType
		}
		if result.Title != "" {
			doc.Title = result.Title
		}
		if result.Summary != "" {
			doc.Summary = result.Summary
		}
		if len(result.Tags) > 0 {
			doc.Tags = result.Tags
		}
		if len(result.Extracted) > 0 {
			doc.Extracted = result.Extracted
		}
		if strings.TrimSpace(result.FullText) != "" {
			doc.PlainText = result.FullText
			if doc.PlainTextSource == "" {
				doc.PlainTextSource = "analysis"
			}
		}
	}
	doc.UpdatedAt = time.Now().UTC()
	return s.saveUnlocked(doc)
}

// PendingAnalysis returns documents flagged for HUGINN.
func (s *Store) PendingAnalysis() ([]Document, error) {
	docs, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0)
	for _, d := range docs {
		if d.NeedsAnalyze {
			out = append(out, d)
		}
	}
	return out, nil
}

// Delete removes the working copy, sidecar metadata and version snapshots.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc, err := s.readDocUnlocked(id)
	if err != nil {
		return err
	}
	if doc == nil {
		return fmt.Errorf("document not found")
	}

	abs := s.AbsPath(doc.RelativePath)
	if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove file: %w", err)
	}
	if err := os.Remove(s.docPath(id)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove sidecar: %w", err)
	}
	if err := os.RemoveAll(s.versionDir(id)); err != nil {
		return fmt.Errorf("remove versions: %w", err)
	}
	return nil
}
