package artifacts

import (
	"fmt"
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
	dir := nativeDir(tool, a.Kind)
	ext := nativeExt(tool)
	return fmt.Sprintf(".%s/%s/%s%s", tool, dir, a.Name, ext)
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
	sb.WriteString("alwaysApply: false\n")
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
		return "rules"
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
