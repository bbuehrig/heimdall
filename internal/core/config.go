package core

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration wraps time.Duration with YAML string support ("5s", "1500ms").
type Duration time.Duration

func (d Duration) Std() time.Duration { return time.Duration(d) }

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err == nil {
		parsed, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		*d = Duration(parsed)
		return nil
	}
	var n int64
	if err := value.Decode(&n); err != nil {
		return fmt.Errorf("duration: %w", err)
	}
	*d = Duration(time.Duration(n))
	return nil
}

// Config is the top-level Heimdall configuration.
type Config struct {
	DataDir string       `yaml:"data_dir"`
	HTTP    HTTPConfig   `yaml:"http"`
	Watch   WatchConfig  `yaml:"watch"`
	Huginn  HuginnConfig `yaml:"huginn"`
	Muninn  MuninnConfig `yaml:"muninn"`
	Skald   SkaldConfig  `yaml:"skald"`
	SMTP    SMTPConfig   `yaml:"smtp"`
	Log     LogConfig    `yaml:"log"`
}

// SMTPConfig is optional outbound mail for the whole app.
type SMTPConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	From     string `yaml:"from"`
	FromName string `yaml:"from_name"`
}

// SkaldConfig controls outbound invoicing.
type SkaldConfig struct {
	Enabled   bool            `yaml:"enabled"`
	OutputDir string          `yaml:"output_dir"`
	SMTP      SkaldSMTPConfig `yaml:"smtp"`
}

// SkaldSMTPConfig is optional; empty host disables send (download still works).
type SkaldSMTPConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	From     string `yaml:"from"`
	FromName string `yaml:"from_name"`
}

// MuninnConfig controls search/archive behaviour.
type MuninnConfig struct {
	// ArchiveDir is a folder under the watch root for physically archived files
	// (default "Archiv"). Empty disables physical moves (soft-flag only).
	ArchiveDir string `yaml:"archive_dir"`
	// AutoArchive runs archive_rules on a timer when true.
	AutoArchive bool `yaml:"auto_archive"`
	// AutoArchiveEvery is the interval between automatic rule runs (default 24h).
	AutoArchiveEvery Duration `yaml:"auto_archive_every"`
	// ArchiveRules match active documents by type and age for auto/manual archive.
	ArchiveRules []ArchiveRule `yaml:"archive_rules"`
}

// ArchiveRule archives documents of given types older than OlderThan.
// Empty DocTypes matches any type. OlderThan accepts Go durations plus Nd / Ny
// (e.g. "365d", "10y", "8760h").
type ArchiveRule struct {
	DocTypes  []string `yaml:"doc_types" json:"doc_types"`
	OlderThan string   `yaml:"older_than" json:"older_than"`
}

type HTTPConfig struct {
	Addr string `yaml:"addr"`
}

type WatchConfig struct {
	Paths          []string `yaml:"paths"`
	PollInterval   Duration `yaml:"poll_interval"`
	Debounce       Duration `yaml:"debounce"`
	UseFSNotify    bool     `yaml:"use_fsnotify"`
	IgnorePatterns []string `yaml:"ignore_patterns"`
}

type HuginnConfig struct {
	Enabled     bool   `yaml:"enabled"`
	Provider    string `yaml:"provider"` // ollama | kronk
	OllamaURL   string `yaml:"ollama_url"`
	KronkURL    string `yaml:"kronk_url"`
	KronkAPIKey string `yaml:"kronk_api_key"` // optional Bearer token
	VisionModel string `yaml:"vision_model"`
	// TextModel classifies/corrects from plain text (office, OCR output).
	// Empty falls back to VisionModel for backward compatibility.
	TextModel string   `yaml:"text_model"`
	Timeout   Duration `yaml:"timeout"`
	MaxPages  int      `yaml:"max_pages"`
	Workers   int      `yaml:"workers"`
	// CorrectOCR asks the LLM to repair Tesseract/vision OCR text before classification.
	CorrectOCR bool `yaml:"correct_ocr"`
}

type LogConfig struct {
	Level string `yaml:"level"`
}

// DefaultConfig returns sensible defaults for local development.
func DefaultConfig() Config {
	home, _ := os.UserHomeDir()
	dataDir := "data"
	if home != "" {
		dataDir = home + "/.heimdall/data"
	}

	return Config{
		DataDir: dataDir,
		HTTP: HTTPConfig{
			Addr: "127.0.0.1:8787",
		},
		Watch: WatchConfig{
			Paths:        nil,
			PollInterval: Duration(5 * time.Second),
			Debounce:     Duration(1500 * time.Millisecond),
			UseFSNotify:  true,
			IgnorePatterns: []string{
				".heimdall",
				".DS_Store",
				"Thumbs.db",
				"~$*",
				".~lock.*",
				"*.tmp",
				"*.temp",
				"*.crdownload",
				"*.part",
				"**/website/**",
				"**/node_modules/**",
			},
		},
		Huginn: HuginnConfig{
			Enabled:     true,
			Provider:    "ollama",
			OllamaURL:   "http://127.0.0.1:11434",
			KronkURL:    "http://127.0.0.1:11435",
			VisionModel: "llama3.2-vision:11b",
			TextModel:   "llama3.2:3b",
			Timeout:     Duration(180 * time.Second),
			MaxPages:    5,
			Workers:     1,
			CorrectOCR:  false,
		},
		Muninn: MuninnConfig{
			ArchiveDir:       "Archiv",
			AutoArchive:      false,
			AutoArchiveEvery: Duration(24 * time.Hour),
			ArchiveRules:     nil,
		},
		Skald: SkaldConfig{
			Enabled:   true,
			OutputDir: "Ausgangsrechnungen",
			SMTP:      SkaldSMTPConfig{Port: 587},
		},
		SMTP: SMTPConfig{Port: 587},
		Log: LogConfig{
			Level: "info",
		},
	}
}

// LoadConfig reads YAML from path and merges with defaults.
func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	if path == "" {
		return cfg, nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	def := DefaultConfig()
	if c.DataDir == "" {
		c.DataDir = def.DataDir
	}
	if c.HTTP.Addr == "" {
		c.HTTP.Addr = def.HTTP.Addr
	}
	if c.Watch.PollInterval == 0 {
		c.Watch.PollInterval = def.Watch.PollInterval
	}
	if c.Watch.Debounce == 0 {
		c.Watch.Debounce = def.Watch.Debounce
	}
	if len(c.Watch.IgnorePatterns) == 0 {
		c.Watch.IgnorePatterns = def.Watch.IgnorePatterns
	}
	if c.Huginn.Provider == "" {
		c.Huginn.Provider = def.Huginn.Provider
	}
	if c.Huginn.OllamaURL == "" {
		c.Huginn.OllamaURL = def.Huginn.OllamaURL
	}
	if c.Huginn.KronkURL == "" {
		c.Huginn.KronkURL = def.Huginn.KronkURL
	}
	if c.Huginn.VisionModel == "" {
		c.Huginn.VisionModel = def.Huginn.VisionModel
	}
	if c.Huginn.TextModel == "" {
		// Prefer dedicated text default; blank YAML key already means use default.
		c.Huginn.TextModel = def.Huginn.TextModel
	}
	if c.Huginn.Timeout == 0 {
		c.Huginn.Timeout = def.Huginn.Timeout
	}
	if c.Huginn.MaxPages == 0 {
		c.Huginn.MaxPages = def.Huginn.MaxPages
	}
	if c.Huginn.Workers == 0 {
		c.Huginn.Workers = def.Huginn.Workers
	}
	if c.Log.Level == "" {
		c.Log.Level = def.Log.Level
	}
	if strings.TrimSpace(c.Muninn.ArchiveDir) == "" {
		c.Muninn.ArchiveDir = def.Muninn.ArchiveDir
	}
	if c.Muninn.AutoArchiveEvery == 0 {
		c.Muninn.AutoArchiveEvery = def.Muninn.AutoArchiveEvery
	}
	// Missing skald section (older configs): turn the module on with defaults.
	skaldAbsent := !c.Skald.Enabled &&
		strings.TrimSpace(c.Skald.OutputDir) == "" &&
		strings.TrimSpace(c.Skald.SMTP.Host) == ""
	if strings.TrimSpace(c.Skald.OutputDir) == "" {
		c.Skald.OutputDir = def.Skald.OutputDir
	}
	if c.Skald.SMTP.Port == 0 {
		c.Skald.SMTP.Port = def.Skald.SMTP.Port
	}
	if c.SMTP.Port == 0 {
		c.SMTP.Port = def.SMTP.Port
	}
	if skaldAbsent {
		c.Skald.Enabled = true
	}
}
