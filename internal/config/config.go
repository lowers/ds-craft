package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

//go:embed default.yaml
var defaultYAML []byte

// Config is the full application configuration.
type Config struct {
	API         APIConfig         `yaml:"api"`
	Models      ModelsConfig      `yaml:"models"`
	Context     ContextConfig     `yaml:"context"`
	Parallel    ParallelConfig    `yaml:"parallel"`
	Modes       ModesConfig       `yaml:"modes"`
	Antilazy    AntilazyConfig    `yaml:"antilazy"`
	Memory      MemoryConfig      `yaml:"memory"`
	TUI         TUIConfig         `yaml:"tui"`
	Preferences PreferencesConfig `yaml:"preferences"`
	Logging     LoggingConfig     `yaml:"logging"`
}

type APIConfig struct {
	BaseURL    string `yaml:"base_url"`
	Key        string `yaml:"key"`
	TimeoutSec int    `yaml:"timeout_sec"`
}

type ModelsConfig struct {
	Foreman  string `yaml:"foreman"`
	Worker   string `yaml:"worker"`
	Thinking bool   `yaml:"thinking"`
}

type ContextConfig struct {
	MaxTokens         int     `yaml:"max_tokens"`
	CompressThreshold float64 `yaml:"compress_threshold"`
	RecentRoundsKeep  int     `yaml:"recent_rounds_keep"`
	SummaryInterval   int     `yaml:"summary_interval"`
}

type ParallelConfig struct {
	MaxWorkers           int `yaml:"max_workers"`
	TimeoutPerWorkerSec  int `yaml:"timeout_per_worker_sec"`
}

type ModesConfig struct {
	Default            string `yaml:"default"`
	AllowRuntimeSwitch bool   `yaml:"allow_runtime_switch"`
}

type AntilazyConfig struct {
	Enabled       bool `yaml:"enabled"`
	MaxRetries    int  `yaml:"max_retries"`
	RequireCompile bool `yaml:"require_compile"`
}

type MemoryConfig struct {
	ProjectDir string `yaml:"project_dir"`
	UserFile   string `yaml:"user_file"`
}

type TUIConfig struct {
	Theme          string `yaml:"theme"`
	ShowSplash     bool   `yaml:"show_splash"`
	ShowThinking   bool   `yaml:"show_thinking"`
	ShowTokenUsage bool   `yaml:"show_token_usage"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

type PreferencesConfig struct {
	AILang       string `yaml:"ai_lang"`       // AI reply language: zh | en
	DisplayLang  string `yaml:"display_lang"`  // Tool display language: zh | en
	OutputFormat string `yaml:"output_format"` // Output format: markdown | html
}

// DefaultYAML returns the embedded default.yaml content.
func DefaultYAML() []byte {
	return defaultYAML
}

// DefaultConfig returns a hardcoded default config (fallback if embed fails).
func DefaultConfig() Config {
	return Config{
		API: APIConfig{
			BaseURL:    "https://api.deepseek.com",
			TimeoutSec: 120,
		},
		Models: ModelsConfig{
			Foreman:  "deepseek-v4-pro",
			Worker:   "deepseek-v4-flash",
			Thinking: true,
		},
		Context: ContextConfig{
			MaxTokens:         1048576,
			CompressThreshold: 0.85,
			RecentRoundsKeep:  10,
			SummaryInterval:   20,
		},
		Parallel: ParallelConfig{
			MaxWorkers:          8,
			TimeoutPerWorkerSec: 300,
		},
		Modes: ModesConfig{
			Default:            "craft",
			AllowRuntimeSwitch: true,
		},
		Antilazy: AntilazyConfig{
			Enabled:       true,
			MaxRetries:    3,
			RequireCompile: true,
		},
		Memory: MemoryConfig{
			ProjectDir: ".ds-craft/memory",
			UserFile:   "~/.ds-craft/user.toml",
		},
		TUI: TUIConfig{
			Theme:          "auto",
			ShowSplash:     true,
			ShowThinking:   true,
			ShowTokenUsage: true,
		},
		Preferences: PreferencesConfig{
			AILang:       "zh",
			DisplayLang:  "zh",
			OutputFormat: "markdown",
		},
		Logging: LoggingConfig{
			Level: "info",
		},
	}
}

// UserConfigPath returns ~/.ds-craft/config.yaml
func UserConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".ds-craft", "config.yaml")
	}
	return filepath.Join(home, ".ds-craft", "config.yaml")
}

// Load reads the user config file and merges non-zero fields into dst.
// Fields present in the user file override dst; others keep dst values.
func Load(dst *Config) error {
	data, err := os.ReadFile(UserConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil // no user config, keep defaults
		}
		return fmt.Errorf("read user config: %w", err)
	}

	var src Config
	if err := yaml.Unmarshal(data, &src); err != nil {
		return fmt.Errorf("parse user config: %w", err)
	}

	mergeConfig(dst, &src)
	return nil
}

// mergeConfig copies non-zero values from src into dst.
func mergeConfig(dst, src *Config) {
	mergeAPI(&dst.API, &src.API)
	mergeModels(&dst.Models, &src.Models)
	mergeContext(&dst.Context, &src.Context)
	mergeParallel(&dst.Parallel, &src.Parallel)
	mergeModes(&dst.Modes, &src.Modes)
	mergeAntilazy(&dst.Antilazy, &src.Antilazy)
	mergeMemory(&dst.Memory, &src.Memory)
	mergeTUI(&dst.TUI, &src.TUI)
	mergePreferences(&dst.Preferences, &src.Preferences)
	mergeLogging(&dst.Logging, &src.Logging)
}

func mergeAPI(dst, src *APIConfig) {
	if src.BaseURL != "" {
		dst.BaseURL = src.BaseURL
	}
	if src.Key != "" {
		dst.Key = src.Key
	}
	if src.TimeoutSec != 0 {
		dst.TimeoutSec = src.TimeoutSec
	}
}

func mergeModels(dst, src *ModelsConfig) {
	if src.Foreman != "" {
		dst.Foreman = src.Foreman
	}
	if src.Worker != "" {
		dst.Worker = src.Worker
	}
	if src.Thinking {
		dst.Thinking = src.Thinking
	}
}

func mergeContext(dst, src *ContextConfig) {
	if src.MaxTokens != 0 {
		dst.MaxTokens = src.MaxTokens
	}
	if src.CompressThreshold != 0 {
		dst.CompressThreshold = src.CompressThreshold
	}
	if src.RecentRoundsKeep != 0 {
		dst.RecentRoundsKeep = src.RecentRoundsKeep
	}
	if src.SummaryInterval != 0 {
		dst.SummaryInterval = src.SummaryInterval
	}
}

func mergeParallel(dst, src *ParallelConfig) {
	if src.MaxWorkers != 0 {
		dst.MaxWorkers = src.MaxWorkers
	}
	if src.TimeoutPerWorkerSec != 0 {
		dst.TimeoutPerWorkerSec = src.TimeoutPerWorkerSec
	}
}

func mergeModes(dst, src *ModesConfig) {
	if src.Default != "" {
		dst.Default = src.Default
	}
	if src.AllowRuntimeSwitch {
		dst.AllowRuntimeSwitch = src.AllowRuntimeSwitch
	}
}

func mergeAntilazy(dst, src *AntilazyConfig) {
	if src.Enabled {
		dst.Enabled = src.Enabled
	}
	if src.MaxRetries != 0 {
		dst.MaxRetries = src.MaxRetries
	}
	if src.RequireCompile {
		dst.RequireCompile = src.RequireCompile
	}
}

func mergeMemory(dst, src *MemoryConfig) {
	if src.ProjectDir != "" {
		dst.ProjectDir = src.ProjectDir
	}
	if src.UserFile != "" {
		dst.UserFile = src.UserFile
	}
}

func mergeTUI(dst, src *TUIConfig) {
	if src.Theme != "" {
		dst.Theme = src.Theme
	}
	// ShowSplash: merge bool (false could be intentional disable, so check yaml tag)
	if src.ShowSplash {
		dst.ShowSplash = src.ShowSplash
	}
	if src.ShowThinking {
		dst.ShowThinking = src.ShowThinking
	}
	if src.ShowTokenUsage {
		dst.ShowTokenUsage = src.ShowTokenUsage
	}
}

func mergeLogging(dst, src *LoggingConfig) {
	if src.Level != "" {
		dst.Level = src.Level
	}
	if src.File != "" {
		dst.File = src.File
	}
}

func mergePreferences(dst, src *PreferencesConfig) {
	if src.AILang != "" {
		dst.AILang = src.AILang
	}
	if src.DisplayLang != "" {
		dst.DisplayLang = src.DisplayLang
	}
	if src.OutputFormat != "" {
		dst.OutputFormat = src.OutputFormat
	}
}

// Save writes the config to ~/.ds-craft/config.yaml
func Save(cfg *Config) error {
	path := UserConfigPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(path, data, 0600)
}
