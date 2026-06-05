package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
)

func TestReadToolArtifacts_StripsFrontmatterAndSkipsClaudeRules(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "skills", "plan.md"), "---\ndescription: Plan\n---\n# Plan")
	writeFile(t, filepath.Join(home, "commands", "run.md"), "# Run")
	writeFile(t, filepath.Join(home, "rules", "ignored.md"), "# Ignored")

	items, err := readToolArtifacts(config.ToolClaude, home)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 Claude artifacts, got %+v", items)
	}
	for _, item := range items {
		if item.Artifact.Kind == artifacts.KindRule {
			t.Fatalf("Claude rule should be ignored: %+v", item)
		}
		if item.Artifact.Name == "plan" && item.Artifact.Content != "# Plan" {
			t.Fatalf("frontmatter was not stripped: %q", item.Artifact.Content)
		}
	}
}

func TestReadToolArtifacts_CursorKinds(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "skills", "plan-work", "SKILL.md"), "---\ndescription: Plan\n---\n# Skill")
	writeFile(t, filepath.Join(home, "commands", "run-tests.md"), "# Command")
	writeFile(t, filepath.Join(home, "command", "wrong.md"), "# Wrong")
	writeFile(t, filepath.Join(home, "rules", "style.mdc"), "---\nalwaysApply: false\n---\n# Rule")
	writeFile(t, filepath.Join(home, "settings.json"), "{}")

	items, err := readToolArtifacts(config.ToolCursor, home)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, item := range items {
		seen[string(item.Artifact.Kind)+"/"+item.Artifact.Name] = item.Artifact.Content
	}
	for _, key := range []string{"skill/plan-work", "command/run-tests", "rule/style"} {
		if _, ok := seen[key]; !ok {
			t.Fatalf("missing %s in %+v", key, seen)
		}
	}
	if _, ok := seen["command/wrong"]; ok {
		t.Fatalf("cursor singular command directory should be ignored: %+v", seen)
	}
	if seen["rule/style"] != "# Rule" {
		t.Fatalf("expected stripped rule body, got %q", seen["rule/style"])
	}
}

func TestBuildPushPlan_CreateUpdateSkipAndConflict(t *testing.T) {
	local := []localMachineArtifact{
		{Tool: "cursor", Artifact: artifacts.Artifact{Name: "new-skill", Kind: artifacts.KindSkill, Content: "# New"}},
		{Tool: "cursor", Artifact: artifacts.Artifact{Name: "changed", Kind: artifacts.KindCommand, Content: "# Local"}},
		{Tool: "cursor", Artifact: artifacts.Artifact{Name: "same", Kind: artifacts.KindRule, Content: "# Same"}},
		{Tool: "claude", Artifact: artifacts.Artifact{Name: "dupe", Kind: artifacts.KindCommand, Content: "# Claude"}},
		{Tool: "cursor", Artifact: artifacts.Artifact{Name: "dupe", Kind: artifacts.KindCommand, Content: "# Cursor"}},
	}
	remote := map[string]artifacts.Artifact{
		"cmd:changed": {Name: "changed", Kind: artifacts.KindCommand, Content: "# Remote"},
		"rul:same":    {Name: "same", Kind: artifacts.KindRule, Content: "# Same"},
	}

	plan := buildPushPlan("1password", local, remote)
	actions := map[string]PushAction{}
	for _, op := range plan {
		actions[op.Title+"/"+op.Tool] = op.Action
	}
	if actions["skl:new-skill/cursor"] != PushCreate {
		t.Fatalf("expected create, got %+v", actions)
	}
	if actions["cmd:changed/cursor"] != PushUpdate {
		t.Fatalf("expected update, got %+v", actions)
	}
	if actions["rul:same/cursor"] != PushSkip {
		t.Fatalf("expected skip, got %+v", actions)
	}
	if actions["cmd:dupe/claude"] != PushConflict || actions["cmd:dupe/cursor"] != PushConflict {
		t.Fatalf("expected conflict choices, got %+v", actions)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
