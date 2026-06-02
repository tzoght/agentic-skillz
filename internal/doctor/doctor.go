package doctor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/install"
)

// ToolInfo describes the health of one external dependency.
type ToolInfo struct {
	Name     string
	Found    bool
	Version  string
	Required bool
}

// Report is the full doctor output.
type Report struct {
	Tools      []ToolInfo
	OPSignedIn bool
	AITools    []AIToolInfo
}

// AIToolInfo describes one AI tool installation state.
type AIToolInfo struct {
	Tool    config.Tool
	HomeDir string
	Exists  bool
	Drift   int // number of changed/missing files
}

func Run(cfg *config.Config) (*Report, error) {
	r := &Report{}

	r.Tools = []ToolInfo{
		probe("op", true),
		probe("git", true),
		probe("go", false),
	}

	// Check 1P sign-in
	if opInstalled(r.Tools) {
		r.OPSignedIn = exec.Command("op", "whoami").Run() == nil
	}

	// AI tool drift
	inst := install.New(cfg)
	for _, tool := range cfg.Tools {
		homeDir := cfg.HomeDir(tool)
		_, statErr := os.Stat(homeDir)
		ai := AIToolInfo{
			Tool:    tool,
			HomeDir: homeDir,
			Exists:  statErr == nil,
		}
		entries, err := inst.Diff([]config.Tool{tool})
		if err == nil {
			for _, e := range entries {
				if e.Status != install.InSync {
					ai.Drift++
				}
			}
		}
		r.AITools = append(r.AITools, ai)
	}

	return r, nil
}

func (r *Report) Print() {
	fmt.Println("=== skillz doctor ===")
	fmt.Println()
	fmt.Println("Dependencies:")
	for _, t := range r.Tools {
		mark := "✓"
		if !t.Found {
			mark = "✗"
		}
		req := ""
		if t.Required {
			req = " (required)"
		}
		version := t.Version
		if !t.Found {
			version = "not found"
		}
		fmt.Printf("  %s  %-6s %s%s\n", mark, t.Name, version, req)
	}
	fmt.Println()

	signIn := "signed in"
	if !r.OPSignedIn {
		signIn = "NOT signed in — run: op signin"
	}
	fmt.Printf("1Password: %s\n", signIn)
	fmt.Println()

	fmt.Println("AI Tools:")
	for _, ai := range r.AITools {
		exists := "installed"
		if !ai.Exists {
			exists = "not found"
		}
		drift := ""
		if ai.Drift > 0 {
			drift = fmt.Sprintf(" (%d file(s) out of sync)", ai.Drift)
		}
		fmt.Printf("  %-8s %s  %s%s\n", ai.Tool, ai.HomeDir, exists, drift)
	}
}

func probe(name string, required bool) ToolInfo {
	path, err := exec.LookPath(name)
	if err != nil {
		return ToolInfo{Name: name, Found: false, Required: required}
	}
	version := versionOf(name, path)
	return ToolInfo{Name: name, Found: true, Version: version, Required: required}
}

func versionOf(name, _ string) string {
	var args []string
	switch name {
	case "op":
		args = []string{"--version"}
	case "git":
		args = []string{"--version"}
	case "go":
		args = []string{"version"}
	default:
		args = []string{"--version"}
	}
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "unknown"
	}
	line := strings.TrimSpace(string(out))
	// Shorten "go version go1.24.3 darwin/arm64" → "go1.24.3"
	if name == "go" {
		parts := strings.Fields(line)
		if len(parts) >= 3 {
			return parts[2]
		}
	}
	// Shorten "git version 2.43.0" → "2.43.0"
	if name == "git" {
		parts := strings.Fields(line)
		if len(parts) >= 3 {
			return parts[2]
		}
	}
	return line
}

func opInstalled(tools []ToolInfo) bool {
	for _, t := range tools {
		if t.Name == "op" {
			return t.Found
		}
	}
	return false
}
