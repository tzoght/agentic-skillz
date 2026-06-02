package config

import (
	"fmt"
	"os"
	"strings"
)

type Tool string

const (
	ToolClaude Tool = "claude"
	ToolCursor Tool = "cursor"
)

var AllTools = []Tool{ToolClaude, ToolCursor}

type Config struct {
	Vault   string
	Item    string
	Tools   []Tool
	DryRun  bool
	RepoDir string
}

func Load() *Config {
	vault := os.Getenv("OP_VAULT")
	if vault == "" {
		vault = "agentic-skillz"
	}
	item := os.Getenv("OP_ITEM")
	if item == "" {
		item = "agentic-skillz"
	}

	tools := AllTools
	if raw := os.Getenv("SKILLZ_TOOLS"); raw != "" {
		tools = parseTools(raw)
	}

	repoDir, _ := os.Getwd()

	return &Config{
		Vault:   vault,
		Item:    item,
		Tools:   tools,
		RepoDir: repoDir,
	}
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
	home, _ := os.UserHomeDir()
	return fmt.Sprintf("%s/.%s", home, t)
}
