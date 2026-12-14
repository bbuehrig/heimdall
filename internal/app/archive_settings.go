package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"heimdall/internal/core"
	"heimdall/internal/muninn"
)

const archiveSettingsFile = "archive_settings.json"

// ArchiveSettingsDTO is the API/UI payload for archive administration.
type ArchiveSettingsDTO struct {
	AutoArchive      bool               `json:"auto_archive"`
	AutoArchiveEvery string             `json:"auto_archive_every"`
	ArchiveDir       string             `json:"archive_dir"`
	ArchiveRules     []core.ArchiveRule `json:"archive_rules"`
	Source           string             `json:"source,omitempty"` // "file" | "config"
}

func (a *App) archiveSettingsPath() string {
	return filepath.Join(a.store.MetaRoot(), archiveSettingsFile)
}

func (a *App) loadArchiveSettingsOverride() {
	raw, err := os.ReadFile(a.archiveSettingsPath())
	if err != nil {
		return
	}
	var dto ArchiveSettingsDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		a.log.Warn("archive settings unreadable", "err", err)
		return
	}
	a.applyArchiveSettingsDTO(dto)
	a.log.Info("archive settings loaded", "path", a.archiveSettingsPath(), "rules", len(dto.ArchiveRules))
}

func (a *App) applyArchiveSettingsDTO(dto ArchiveSettingsDTO) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	if dto.ArchiveDir != "" {
		a.cfg.Muninn.ArchiveDir = dto.ArchiveDir
		a.store.SetArchiveDir(dto.ArchiveDir)
	}
	a.cfg.Muninn.AutoArchive = dto.AutoArchive
	if dto.AutoArchiveEvery != "" {
		if d, err := muninn.ParseAgeDuration(dto.AutoArchiveEvery); err == nil {
			a.cfg.Muninn.AutoArchiveEvery = core.Duration(d)
		} else if d, err := time.ParseDuration(dto.AutoArchiveEvery); err == nil {
			a.cfg.Muninn.AutoArchiveEvery = core.Duration(d)
		}
	}
	if dto.ArchiveRules != nil {
		a.cfg.Muninn.ArchiveRules = dto.ArchiveRules
	}
}

func (a *App) GetArchiveSettings() ArchiveSettingsDTO {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	src := "config"
	if _, err := os.Stat(a.archiveSettingsPath()); err == nil {
		src = "file"
	}
	every := formatArchiveEvery(a.cfg.Muninn.AutoArchiveEvery.Std())
	rules := append([]core.ArchiveRule(nil), a.cfg.Muninn.ArchiveRules...)
	if rules == nil {
		rules = []core.ArchiveRule{}
	}
	return ArchiveSettingsDTO{
		AutoArchive:      a.cfg.Muninn.AutoArchive,
		AutoArchiveEvery: every,
		ArchiveDir:       a.cfg.Muninn.ArchiveDir,
		ArchiveRules:     rules,
		Source:           src,
	}
}

func formatArchiveEvery(d time.Duration) string {
	if d <= 0 {
		return "24h"
	}
	if d%(24*time.Hour) == 0 {
		return fmt.Sprintf("%dh", int(d/time.Hour))
	}
	return d.String()
}

func (a *App) SaveArchiveSettings(dto ArchiveSettingsDTO) (ArchiveSettingsDTO, error) {
	// Validate rules before write.
	for i, r := range dto.ArchiveRules {
		if _, err := muninn.ParseAgeDuration(r.OlderThan); err != nil {
			return ArchiveSettingsDTO{}, fmt.Errorf("archive_rules[%d]: %w", i, err)
		}
	}
	if dto.AutoArchiveEvery != "" {
		if _, err := muninn.ParseAgeDuration(dto.AutoArchiveEvery); err != nil {
			if _, err2 := time.ParseDuration(dto.AutoArchiveEvery); err2 != nil {
				return ArchiveSettingsDTO{}, fmt.Errorf("auto_archive_every: %v", err)
			}
		}
	}
	if dto.ArchiveDir == "" {
		dto.ArchiveDir = "Archiv"
	}
	if dto.ArchiveRules == nil {
		dto.ArchiveRules = []core.ArchiveRule{}
	}

	path := a.archiveSettingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return ArchiveSettingsDTO{}, err
	}
	raw, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return ArchiveSettingsDTO{}, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return ArchiveSettingsDTO{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return ArchiveSettingsDTO{}, err
	}

	a.applyArchiveSettingsDTO(dto)
	return a.GetArchiveSettings(), nil
}

func (a *App) snapshotArchiveRules() []core.ArchiveRule {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return append([]core.ArchiveRule(nil), a.cfg.Muninn.ArchiveRules...)
}

func (a *App) snapshotAutoArchive() (bool, time.Duration) {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	every := a.cfg.Muninn.AutoArchiveEvery.Std()
	return a.cfg.Muninn.AutoArchive, every
}
