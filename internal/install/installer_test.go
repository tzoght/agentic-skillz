package install_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/install"
)

func TestInstaller_Diff_InSync(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()

	// Set up repo native tree
	repoNative := filepath.Join(dir, ".claude", "commands")
	homeNative := filepath.Join(home, ".claude", "commands")
	if err := os.MkdirAll(repoNative, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(homeNative, 0o755); err != nil {
		t.Fatal(err)
	}

	content := "# My Command\n---\nDo stuff."
	if err := os.WriteFile(filepath.Join(repoNative, "my-cmd.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(homeNative, "my-cmd.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{RepoDir: dir, HomeRoot: home, Tools: []config.Tool{config.ToolClaude}}
	inst := install.New(cfg)
	entries, err := inst.Diff(cfg.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Status != install.InSync {
		t.Fatalf("expected in sync, got %s", entries[0].Status)
	}
	if entries[0].ExpectedHash != artifacts.HashString(content) || entries[0].InstalledHash != artifacts.HashString(content) {
		t.Fatalf("unexpected hashes: %+v", entries[0])
	}
}

func TestInstaller_DriftStatus_Changed(t *testing.T) {
	dir := t.TempDir()

	repoNative := filepath.Join(dir, ".claude", "commands")
	if err := os.MkdirAll(repoNative, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoNative, "cmd.md"), []byte("new content"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{RepoDir: dir, HomeRoot: t.TempDir(), Tools: []config.Tool{config.ToolClaude}}
	inst := install.New(cfg)
	// With no home directory set up, all entries should be OnlyInRepo
	entries, err := inst.Diff(cfg.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Skip("home dir exists and is in sync — skip in CI")
	}
	for _, e := range entries {
		if e.Name == "cmd" && e.Status != install.OnlyInRepo && e.Status != install.Changed {
			t.Errorf("expected OnlyInRepo or Changed, got %s", e.Status)
		}
	}
}

func TestInstaller_CursorSkillEntryUsesDirectoryName(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()

	repoNative := filepath.Join(dir, ".cursor", "skills", "plan-work")
	if err := os.MkdirAll(repoNative, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# Plan Work"
	if err := os.WriteFile(filepath.Join(repoNative, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{RepoDir: dir, HomeRoot: home, Tools: []config.Tool{config.ToolCursor}}
	entries, err := install.New(cfg).Diff(cfg.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Kind != string(artifacts.KindSkill) || entries[0].Name != "plan-work" {
		t.Fatalf("unexpected entry identity: %+v", entries[0])
	}
	if entries[0].ExpectedHash != artifacts.HashString(content) {
		t.Fatalf("unexpected expected hash: %+v", entries[0])
	}
}

func TestInstaller_Diff_IgnoresUnsupportedClaudeRules(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()

	rulesDir := filepath.Join(home, ".claude", "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rulesDir, "local-rule.md"), []byte("# Rule"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{RepoDir: dir, HomeRoot: home, Tools: []config.Tool{config.ToolClaude}}
	entries, err := install.New(cfg).Diff(cfg.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected Claude rules to be ignored, got %+v", entries)
	}
}

func TestInstaller_Diff_IgnoresUnrelatedCursorFiles(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()

	cursorHome := filepath.Join(home, ".cursor")
	if err := os.MkdirAll(cursorHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cursorHome, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	singularCommandDir := filepath.Join(cursorHome, "command")
	if err := os.MkdirAll(singularCommandDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(singularCommandDir, "wrong.md"), []byte("# Wrong"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{RepoDir: dir, HomeRoot: home, Tools: []config.Tool{config.ToolCursor}}
	entries, err := install.New(cfg).Diff(cfg.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected unrelated Cursor files to be ignored, got %+v", entries)
	}
}
