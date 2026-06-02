package artifacts_test

import (
	"strings"
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
)

func TestRender_ClaudeAddsYAMLFrontmatter(t *testing.T) {
	a := artifacts.Artifact{
		Name:    "my-skill",
		Kind:    artifacts.KindSkill,
		Content: "# My Skill\nDo something.",
	}
	rendered := a.Render(config.ToolClaude)
	if !strings.HasPrefix(rendered, "---\n") {
		t.Errorf("expected YAML frontmatter, got: %q", rendered[:50])
	}
	if !strings.Contains(rendered, "description:") {
		t.Error("expected 'description:' in frontmatter")
	}
	if !strings.Contains(rendered, "# My Skill") {
		t.Error("expected original content after frontmatter")
	}
}

func TestRender_CursorAddsAlwaysApply(t *testing.T) {
	a := artifacts.Artifact{
		Name:    "my-rule",
		Kind:    artifacts.KindRule,
		Content: "# Rule\nFollow this.",
	}
	rendered := a.Render(config.ToolCursor)
	if !strings.Contains(rendered, "alwaysApply: false") {
		t.Error("expected 'alwaysApply: false' for cursor")
	}
}

func TestNativePath_Claude(t *testing.T) {
	a := artifacts.Artifact{Name: "foo", Kind: artifacts.KindCommand}
	path := a.NativePath(config.ToolClaude)
	if path != ".claude/commands/foo.md" {
		t.Errorf("unexpected path: %s", path)
	}
}

func TestNativePath_Cursor(t *testing.T) {
	a := artifacts.Artifact{Name: "bar", Kind: artifacts.KindRule}
	path := a.NativePath(config.ToolCursor)
	if path != ".cursor/rules/bar.mdc" {
		t.Errorf("unexpected path: %s", path)
	}
}
