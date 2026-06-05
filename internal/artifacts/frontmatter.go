package artifacts

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/config"
)

// Render returns the artifact content formatted for the given tool,
// with the appropriate frontmatter prepended.
func (a *Artifact) Render(tool config.Tool) string {
	switch tool {
	case config.ToolClaude:
		return a.renderClaude()
	case config.ToolCursor:
		return a.renderCursor()
	default:
		return a.Content
	}
}

// NativePath returns the in-repo path for the rendered artifact under .<tool>/.
func (a *Artifact) NativePath(tool config.Tool) string {
	if !SupportedByTool(tool, a.Kind) {
		return ""
	}
	switch tool {
	case config.ToolCursor:
		switch a.Kind {
		case KindSkill:
			return filepath.ToSlash(filepath.Join(".cursor", "skills", a.Name, "SKILL.md"))
		case KindCommand:
			return filepath.ToSlash(filepath.Join(".cursor", "commands", a.Name+".md"))
		case KindRule:
			return filepath.ToSlash(filepath.Join(".cursor", "rules", a.Name+".mdc"))
		}
	case config.ToolClaude:
		return fmt.Sprintf(".claude/%s/%s.md", nativeDir(tool, a.Kind), a.Name)
	}
	return fmt.Sprintf(".%s/%s/%s%s", tool, nativeDir(tool, a.Kind), a.Name, nativeExt(tool))
}

func SupportedByTool(tool config.Tool, kind Kind) bool {
	switch tool {
	case config.ToolCursor:
		return kind == KindSkill || kind == KindCommand || kind == KindRule
	case config.ToolClaude:
		return kind == KindSkill || kind == KindCommand
	default:
		return false
	}
}

func (a *Artifact) renderClaude() string {
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("description: %s\n", firstLine(a.Content)))
	sb.WriteString("---\n")
	sb.WriteString(a.Content)
	return sb.String()
}

func (a *Artifact) renderCursor() string {
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("description: %s\n", firstLine(a.Content)))
	if a.Kind == KindRule {
		sb.WriteString("alwaysApply: false\n")
	}
	sb.WriteString("---\n")
	sb.WriteString(a.Content)
	return sb.String()
}

func nativeDir(tool config.Tool, kind Kind) string {
	switch tool {
	case config.ToolClaude:
		switch kind {
		case KindCommand:
			return "commands"
		case KindSkill:
			return "skills"
		case KindRule:
			return "rules"
		}
	case config.ToolCursor:
		switch kind {
		case KindCommand:
			return "commands"
		case KindSkill:
			return "skills"
		case KindRule:
			return "rules"
		}
	}
	return string(kind) + "s"
}

func nativeExt(tool config.Tool) string {
	switch tool {
	case config.ToolCursor:
		return ".mdc"
	default:
		return ".md"
	}
}

// firstLine returns the first non-empty line of content (stripped of '#' prefixes).
func firstLine(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#")
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return "no description"
}
