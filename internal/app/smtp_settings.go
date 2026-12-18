package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"heimdall/internal/core"
	"heimdall/internal/skald"
)

const smtpSettingsFile = "smtp_settings.json"

// SMTPSettingsDTO is the API/UI payload for global outbound mail.
type SMTPSettingsDTO struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	User        string `json:"user,omitempty"`
	Password    string `json:"password,omitempty"`
	From        string `json:"from,omitempty"`
	FromName    string `json:"from_name,omitempty"`
	PasswordSet bool   `json:"password_set,omitempty"`
	Source      string `json:"source,omitempty"` // "file" | "config"
}

func (a *App) smtpSettingsPath() string {
	return filepath.Join(a.store.MetaRoot(), smtpSettingsFile)
}

func (a *App) loadSMTPSettings() {
	cfg, src := a.resolveSMTPFallback()
	if raw, err := os.ReadFile(a.smtpSettingsPath()); err == nil {
		var dto SMTPSettingsDTO
		if err := json.Unmarshal(raw, &dto); err != nil {
			a.log.Warn("smtp settings unreadable", "err", err)
		} else {
			cfg = smtpFromDTO(dto)
			src = "file"
		}
	}
	a.applySMTP(cfg, src)
	_, addr := skald.NormalizeSMTPIdentity(cfg.From, cfg.FromName, cfg.User)
	a.log.Info("smtp settings loaded", "source", src, "configured", cfg.Host != "" && addr != "")
}

func (a *App) resolveSMTPFallback() (core.SMTPConfig, string) {
	if smtp := smtpFromSkaldFile(filepath.Join(a.store.MetaRoot(), "skald", "settings.json")); smtp.Host != "" || smtp.From != "" || smtp.User != "" {
		return smtp, "config"
	}
	if strings.TrimSpace(a.cfg.SMTP.Host) != "" || strings.TrimSpace(a.cfg.SMTP.From) != "" {
		cfg := a.cfg.SMTP
		if cfg.Port == 0 {
			cfg.Port = 587
		}
		return cfg, "config"
	}
	cfg := core.SMTPConfig{
		Host:     a.cfg.Skald.SMTP.Host,
		Port:     a.cfg.Skald.SMTP.Port,
		User:     a.cfg.Skald.SMTP.User,
		Password: a.cfg.Skald.SMTP.Password,
		From:     a.cfg.Skald.SMTP.From,
		FromName: a.cfg.Skald.SMTP.FromName,
	}
	if cfg.Port == 0 {
		cfg.Port = 587
	}
	return cfg, "config"
}

func smtpFromSkaldFile(path string) core.SMTPConfig {
	raw, err := os.ReadFile(path)
	if err != nil {
		return core.SMTPConfig{}
	}
	var st struct {
		SMTP *skald.SMTPSettings `json:"smtp"`
	}
	if err := json.Unmarshal(raw, &st); err != nil || st.SMTP == nil {
		return core.SMTPConfig{}
	}
	port := st.SMTP.Port
	if port == 0 {
		port = 587
	}
	return core.SMTPConfig{
		Host:     strings.TrimSpace(st.SMTP.Host),
		Port:     port,
		User:     strings.TrimSpace(st.SMTP.User),
		Password: st.SMTP.Password,
		From:     strings.TrimSpace(st.SMTP.From),
	}
}

func smtpFromDTO(dto SMTPSettingsDTO) core.SMTPConfig {
	port := dto.Port
	if port == 0 {
		port = 587
	}
	return core.SMTPConfig{
		Host:     strings.TrimSpace(dto.Host),
		Port:     port,
		User:     strings.TrimSpace(dto.User),
		Password: dto.Password,
		From:     strings.TrimSpace(dto.From),
		FromName: strings.TrimSpace(dto.FromName),
	}
}

func (a *App) applySMTP(cfg core.SMTPConfig, src string) {
	if cfg.Port == 0 {
		cfg.Port = 587
	}
	a.settingsMu.Lock()
	a.cfg.SMTP = cfg
	a.smtpSource = src
	a.settingsMu.Unlock()
	if a.skald != nil {
		name, addr := skald.NormalizeSMTPIdentity(cfg.From, cfg.FromName, cfg.User)
		a.skald.SetSMTP(skald.SMTPConfig{
			Host:     cfg.Host,
			Port:     cfg.Port,
			User:     cfg.User,
			Password: cfg.Password,
			From:     addr,
			FromName: name,
		})
	}
}

func (a *App) GetSMTPSettings() SMTPSettingsDTO {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	port := a.cfg.SMTP.Port
	if port == 0 {
		port = 587
	}
	src := a.smtpSource
	if src == "" {
		src = "config"
	}
	name, addr := skald.NormalizeSMTPIdentity(a.cfg.SMTP.From, a.cfg.SMTP.FromName, a.cfg.SMTP.User)
	from := addr
	if from == "" {
		from = a.cfg.SMTP.From
	}
	return SMTPSettingsDTO{
		Host:        a.cfg.SMTP.Host,
		Port:        port,
		User:        a.cfg.SMTP.User,
		From:        from,
		FromName:    name,
		PasswordSet: a.cfg.SMTP.Password != "",
		Source:      src,
	}
}

func (a *App) SaveSMTPSettings(dto SMTPSettingsDTO) (SMTPSettingsDTO, error) {
	a.settingsMu.RLock()
	prev := a.cfg.SMTP
	a.settingsMu.RUnlock()

	cfg := smtpFromDTO(dto)
	if cfg.Password == "" {
		cfg.Password = prev.Password
	}
	if cfg.Host != "" {
		name, addr := skald.NormalizeSMTPIdentity(cfg.From, cfg.FromName, cfg.User)
		if addr == "" {
			return SMTPSettingsDTO{}, fmt.Errorf("smtp from must be an e-mail address")
		}
		cfg.From = addr
		cfg.FromName = name
	}

	path := a.smtpSettingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return SMTPSettingsDTO{}, err
	}
	stored := SMTPSettingsDTO{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		From:     cfg.From,
		FromName: cfg.FromName,
	}
	raw, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return SMTPSettingsDTO{}, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return SMTPSettingsDTO{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return SMTPSettingsDTO{}, err
	}
	a.applySMTP(cfg, "file")
	return a.GetSMTPSettings(), nil
}
