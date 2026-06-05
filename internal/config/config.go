package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Tool string

const (
	ToolClaude Tool = "claude"
	ToolCursor Tool = "cursor"
)

var AllTools = []Tool{ToolClaude, ToolCursor}

type Config struct {
	Vault        string
	Item         string
	Tools        []Tool
	DryRun       bool
	RepoDir      string
	LocalDir     string
	HomeRoot     string
	ToolHomes    map[Tool]string
	ConfigPath   string
	ConfigLoaded bool
	Monitoring   MonitoringConfig
	OnePassword  SourceConfig
	LocalSource  SourceConfig
}

type MonitoringConfig struct {
	Enabled         bool
	Interval        time.Duration
	WatchFileSystem bool
}

type SourceConfig struct {
	Enabled bool
	Vault   string
}

type fileConfig struct {
	LocalDir   string                    `yaml:"localDir"`
	Tools      map[string]toolFileConfig `yaml:"tools"`
	Monitoring monitoringFileConfig      `yaml:"monitoring"`
	Sources    sourcesFileConfig         `yaml:"sources"`
}

type EditableConfig struct {
	LocalDir               string `json:"localDir"`
	OnePasswordEnabled     bool   `json:"onePasswordEnabled"`
	OnePasswordVault       string `json:"onePasswordVault"`
	LocalSourceEnabled     bool   `json:"localSourceEnabled"`
	ClaudeEnabled          bool   `json:"claudeEnabled"`
	ClaudeHomeDir          string `json:"claudeHomeDir"`
	CursorEnabled          bool   `json:"cursorEnabled"`
	CursorHomeDir          string `json:"cursorHomeDir"`
	MonitoringEnabled      bool   `json:"monitoringEnabled"`
	MonitoringInterval     string `json:"monitoringInterval"`
	MonitoringWatchEnabled bool   `json:"monitoringWatchEnabled"`
}

type toolFileConfig struct {
	Enabled *bool  `yaml:"enabled"`
	HomeDir string `yaml:"homeDir"`
}

type monitoringFileConfig struct {
	Enabled         *bool  `yaml:"enabled"`
	Interval        string `yaml:"interval"`
	WatchFileSystem *bool  `yaml:"watchFileSystem"`
}

type sourcesFileConfig struct {
	OnePassword sourceFileConfig `yaml:"onePassword"`
	Local       sourceFileConfig `yaml:"local"`
}

type sourceFileConfig struct {
	Enabled *bool  `yaml:"enabled"`
	Vault   string `yaml:"vault"`
}

func Load() *Config {
	cfg := defaults()
	cfg.ConfigPath = DefaultPath()
	if data, err := os.ReadFile(cfg.ConfigPath); err == nil {
		var fc fileConfig
		if yaml.Unmarshal(data, &fc) == nil {
			applyFileConfig(cfg, fc)
			cfg.ConfigLoaded = true
		}
	}

	vault := os.Getenv("OP_VAULT")
	if vault == "" {
		vault = cfg.Vault
	}
	item := os.Getenv("OP_ITEM")
	if item == "" {
		item = cfg.Item
	}

	tools := cfg.Tools
	if raw := os.Getenv("SKILLZ_TOOLS"); raw != "" {
		tools = parseTools(raw)
	}

	if raw := os.Getenv("SKILLZ_LOCAL_DIR"); raw != "" {
		cfg.LocalDir = expandPath(raw)
	}
	repoDir := cfg.LocalDir

	cfg.Vault = vault
	cfg.Item = item
	cfg.Tools = tools
	cfg.RepoDir = repoDir
	if cfg.OnePassword.Vault == "" {
		cfg.OnePassword.Vault = vault
	}
	return cfg
}

func defaults() *Config {
	return &Config{
		Vault:      "agentic-skillz",
		Item:       "agentic-skillz",
		LocalDir:   DefaultLocalDir(),
		Tools:      AllTools,
		ToolHomes:  map[Tool]string{},
		Monitoring: MonitoringConfig{Enabled: true, Interval: 5 * time.Minute, WatchFileSystem: true},
		OnePassword: SourceConfig{
			Enabled: true,
			Vault:   "agentic-skillz",
		},
		LocalSource: SourceConfig{Enabled: true},
	}
}

func DefaultPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "skillz", "config.yaml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "skillz", "config.yaml")
}

func DefaultLocalDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "skillz", "agent", "config")
}

func applyFileConfig(cfg *Config, fc fileConfig) {
	if fc.LocalDir != "" {
		cfg.LocalDir = expandPath(fc.LocalDir)
	}
	var tools []Tool
	for _, tool := range AllTools {
		raw := fc.Tools[string(tool)]
		enabled := true
		if raw.Enabled != nil {
			enabled = *raw.Enabled
		}
		if raw.HomeDir != "" {
			cfg.ToolHomes[tool] = expandPath(raw.HomeDir)
		}
		if enabled {
			tools = append(tools, tool)
		}
	}
	if fc.Tools != nil {
		cfg.Tools = tools
	}

	if fc.Monitoring.Enabled != nil {
		cfg.Monitoring.Enabled = *fc.Monitoring.Enabled
	}
	if fc.Monitoring.Interval != "" {
		if d, err := time.ParseDuration(fc.Monitoring.Interval); err == nil {
			cfg.Monitoring.Interval = d
		}
	}
	if fc.Monitoring.WatchFileSystem != nil {
		cfg.Monitoring.WatchFileSystem = *fc.Monitoring.WatchFileSystem
	}

	if fc.Sources.OnePassword.Enabled != nil {
		cfg.OnePassword.Enabled = *fc.Sources.OnePassword.Enabled
	}
	if fc.Sources.OnePassword.Vault != "" {
		cfg.OnePassword.Vault = fc.Sources.OnePassword.Vault
		cfg.Vault = fc.Sources.OnePassword.Vault
	}
	if fc.Sources.Local.Enabled != nil {
		cfg.LocalSource.Enabled = *fc.Sources.Local.Enabled
	}
}

func expandPath(path string) string {
	if path == "~" {
		home, _ := os.UserHomeDir()
		return home
	}
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}
	return path
}

func parseTools(s string) []Tool {
	var tools []Tool
	for _, t := range strings.Split(s, ",") {
		t = strings.TrimSpace(strings.ToLower(t))
		switch Tool(t) {
		case ToolClaude, ToolCursor:
			tools = append(tools, Tool(t))
		}
	}
	return tools
}

func (c *Config) WithVault(v string) *Config {
	if v != "" {
		c.Vault = v
	}
	return c
}

func (c *Config) WithItem(i string) *Config {
	if i != "" {
		c.Item = i
	}
	return c
}

func (c *Config) WithOnlyTool(t string) (*Config, error) {
	if t == "" {
		return c, nil
	}
	tool := Tool(strings.ToLower(t))
	for _, allowed := range AllTools {
		if tool == allowed {
			c.Tools = []Tool{tool}
			return c, nil
		}
	}
	return nil, fmt.Errorf("unknown tool %q (allowed: claude, cursor)", t)
}

// NativeDir returns the in-repo native tree path for a tool (e.g. ".claude").
func (c *Config) NativeDir(t Tool) string {
	return fmt.Sprintf(".%s", t)
}

// HomeDir returns the user's home tool directory (e.g. "~/.claude").
func (c *Config) HomeDir(t Tool) string {
	if c.ToolHomes != nil && c.ToolHomes[t] != "" {
		return c.ToolHomes[t]
	}
	home := c.HomeRoot
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return fmt.Sprintf("%s/.%s", home, t)
}

func (c *Config) ToolEnabled(t Tool) bool {
	for _, tool := range c.Tools {
		if tool == t {
			return true
		}
	}
	return false
}

func (c *Config) MonitoringIntervalString() string {
	if c.Monitoring.Interval == 0 {
		return ""
	}
	return c.Monitoring.Interval.String()
}

func SaveOnePasswordVault(path, vault string) error {
	var fc fileConfig
	if data, err := os.ReadFile(path); err == nil {
		_ = yaml.Unmarshal(data, &fc)
	}
	fc.Sources.OnePassword.Vault = vault
	if fc.Sources.OnePassword.Enabled == nil {
		enabled := true
		fc.Sources.OnePassword.Enabled = &enabled
	}
	data, err := yaml.Marshal(fc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func SaveEditable(path string, editable EditableConfig) error {
	fc := fileConfig{
		LocalDir: editable.LocalDir,
		Tools: map[string]toolFileConfig{
			string(ToolClaude): {
				Enabled: boolPtr(editable.ClaudeEnabled),
				HomeDir: editable.ClaudeHomeDir,
			},
			string(ToolCursor): {
				Enabled: boolPtr(editable.CursorEnabled),
				HomeDir: editable.CursorHomeDir,
			},
		},
		Monitoring: monitoringFileConfig{
			Enabled:         boolPtr(editable.MonitoringEnabled),
			Interval:        editable.MonitoringInterval,
			WatchFileSystem: boolPtr(editable.MonitoringWatchEnabled),
		},
		Sources: sourcesFileConfig{
			OnePassword: sourceFileConfig{
				Enabled: boolPtr(editable.OnePasswordEnabled),
				Vault:   editable.OnePasswordVault,
			},
			Local: sourceFileConfig{
				Enabled: boolPtr(editable.LocalSourceEnabled),
			},
		},
	}
	data, err := yaml.Marshal(fc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (c *Config) Editable() EditableConfig {
	return EditableConfig{
		LocalDir:               c.LocalDir,
		OnePasswordEnabled:     c.OnePassword.Enabled,
		OnePasswordVault:       c.OnePassword.Vault,
		LocalSourceEnabled:     c.LocalSource.Enabled,
		ClaudeEnabled:          c.ToolEnabled(ToolClaude),
		ClaudeHomeDir:          c.HomeDir(ToolClaude),
		CursorEnabled:          c.ToolEnabled(ToolCursor),
		CursorHomeDir:          c.HomeDir(ToolCursor),
		MonitoringEnabled:      c.Monitoring.Enabled,
		MonitoringInterval:     c.MonitoringIntervalString(),
		MonitoringWatchEnabled: c.Monitoring.WatchFileSystem,
	}
}

func boolPtr(v bool) *bool {
	return &v
}
