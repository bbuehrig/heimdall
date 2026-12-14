package vakt

import (
	"path/filepath"
	"strings"

	"heimdall/internal/storage"
)

func shouldIgnore(relPath string, patterns []string) bool {
	relPath = filepath.ToSlash(relPath)
	base := filepath.Base(relPath)

	if strings.Contains(relPath, "/"+storage.MetaDirName+"/") ||
		strings.HasPrefix(relPath, storage.MetaDirName+"/") ||
		relPath == storage.MetaDirName {
		return true
	}

	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == storage.MetaDirName && (relPath == p || strings.HasPrefix(relPath, p+"/")) {
			return true
		}
		// **/dir/** → ignore any path containing /dir/
		if strings.HasPrefix(p, "**/") && strings.HasSuffix(p, "/**") {
			seg := strings.TrimSuffix(strings.TrimPrefix(p, "**/"), "/**")
			if seg != "" && (strings.Contains(relPath, "/"+seg+"/") || strings.HasPrefix(relPath, seg+"/") || relPath == seg) {
				return true
			}
			continue
		}
		if matched, _ := filepath.Match(p, base); matched {
			return true
		}
		if matched, _ := filepath.Match(p, relPath); matched {
			return true
		}
		if strings.Contains(p, "/") {
			if matched, _ := filepath.Match(p, relPath); matched {
				return true
			}
		}
	}

	// Office / temp lock files
	if strings.HasPrefix(base, "~$") || strings.HasPrefix(base, ".~") {
		return true
	}
	return false
}

func isSupportedDocument(path string) bool {
	return storage.IsSupportedDocument(path)
}
