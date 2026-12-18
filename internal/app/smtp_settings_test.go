package app

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"heimdall/internal/core"
	"heimdall/internal/storage"
)

func TestSMTPSettingsSaveKeepsPasswordAndOmitsItOnGet(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{
		cfg:   core.DefaultConfig(),
		log:   slog.Default(),
		store: store,
	}
	a.cfg.SMTP = core.SMTPConfig{Host: "smtp.config.test", Port: 587, From: "cfg@example.test", Password: "config-secret"}
	a.loadSMTPSettings()

	got := a.GetSMTPSettings()
	if got.Host != "smtp.config.test" || got.Password != "" || !got.PasswordSet {
		t.Fatalf("GET smtp = %#v", got)
	}

	saved, err := a.SaveSMTPSettings(SMTPSettingsDTO{
		Host: "smtp.ui.test", Port: 465, User: "ui", From: "ui@example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Host != "smtp.ui.test" || saved.Port != 465 || saved.Password != "" || !saved.PasswordSet {
		t.Fatalf("saved = %#v", saved)
	}
	if a.cfg.SMTP.Password != "config-secret" {
		t.Fatalf("password = %q", a.cfg.SMTP.Password)
	}

	raw, err := os.ReadFile(filepath.Join(store.MetaRoot(), smtpSettingsFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"host": "smtp.ui.test"`) || !strings.Contains(string(raw), `"password": "config-secret"`) {
		t.Fatalf("file = %s", raw)
	}
}

func TestSMTPSettingsTreatsDisplayNameFromAsName(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"host":"mail.example.test","port":587,"user":"no-reply@2bconsult.eu","from":"HEIMDALL - 2bconsult.eu","password":"secret"}`)
	if err := os.WriteFile(filepath.Join(store.MetaRoot(), smtpSettingsFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: core.DefaultConfig(), log: slog.Default(), store: store}
	a.loadSMTPSettings()
	got := a.GetSMTPSettings()
	if got.From != "no-reply@2bconsult.eu" || got.FromName != "HEIMDALL - 2bconsult.eu" {
		t.Fatalf("normalized = %#v", got)
	}
}

func TestSMTPSettingsReadsSkaldFallback(t *testing.T) {
	root := t.TempDir()
	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(store.MetaRoot(), "skald")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"output_dir":"Ausgangsrechnungen","smtp":{"host":"smtp.skald.test","port":2525,"from":"skald@example.test","password":"skald-secret"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: core.DefaultConfig(), log: slog.Default(), store: store}
	a.loadSMTPSettings()
	got := a.GetSMTPSettings()
	if got.Host != "smtp.skald.test" || got.Port != 2525 || got.From != "skald@example.test" || !got.PasswordSet {
		t.Fatalf("fallback = %#v", got)
	}
}
