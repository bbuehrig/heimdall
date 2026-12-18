package skald

import (
	"path/filepath"
	"testing"
)

func TestSMTPConfigAndGlobalOverride(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{
		Enabled:   true,
		OutputDir: "Ausgangsrechnungen",
		SMTP: SMTPConfig{
			Host: "smtp.config.test", Port: 587, User: "cfg", Password: "config-secret", From: "cfg@example.test",
		},
	}, filepath.Join(root, ".heimdall"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !svc.SMTPConfigured() {
		t.Fatal("expected config SMTP to count as configured")
	}
	got, err := svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.SMTP != nil {
		t.Fatalf("invoice settings should not expose SMTP: %#v", got.SMTP)
	}

	svc.SetSMTP(SMTPConfig{Host: "smtp.global.test", Port: 465, User: "ui", Password: "global-secret", From: "ui@example.test"})
	smtp := svc.EffectiveSMTP()
	if smtp.Host != "smtp.global.test" || smtp.Port != 465 || smtp.From != "ui@example.test" || smtp.Password != "global-secret" {
		t.Fatalf("effective smtp = %#v", smtp)
	}

	if err := svc.SaveSettings(ModuleSettings{OutputDir: "Rechnungen"}); err != nil {
		t.Fatal(err)
	}
	if svc.EffectiveOutputDir() != "Rechnungen" {
		t.Fatalf("output dir = %q", svc.EffectiveOutputDir())
	}
	if svc.EffectiveSMTP().Host != "smtp.global.test" {
		t.Fatalf("saving output dir changed smtp: %#v", svc.EffectiveSMTP())
	}
}
