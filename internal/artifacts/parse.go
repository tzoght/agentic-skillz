package artifacts

import (
	"strings"

	"github.com/tzoght/agentic-skillz/internal/op"
)

var titlePrefixes = map[string]Kind{
	"skl": KindSkill,
	"cmd": KindCommand,
	"rul": KindRule,
}

// FromItems extracts artifacts from prefixed 1Password Secure Notes.
// Titles must use skl:<name>, cmd:<name>, or rul:<name>; note bodies become content.
func FromItems(items []op.Item) []Artifact {
	var all []Artifact
	for i := range items {
		if a, ok := FromItem(&items[i]); ok {
			all = append(all, a)
		}
	}
	return all
}

// FromItem extracts a single artifact from a prefixed 1Password Secure Note.
func FromItem(item *op.Item) (Artifact, bool) {
	kind, name, ok := KindAndNameFromTitle(item.Title)
	if !ok {
		return Artifact{}, false
	}
	content := item.NoteContent()
	if strings.TrimSpace(content) == "" {
		return Artifact{}, false
	}
	return Artifact{
		Name:    name,
		Kind:    kind,
		Content: content,
	}, true
}

// KindAndNameFromTitle parses the vault naming convention used for artifacts.
func KindAndNameFromTitle(title string) (Kind, string, bool) {
	prefix, rawName, ok := strings.Cut(strings.TrimSpace(title), ":")
	if !ok {
		return "", "", false
	}
	kind, ok := titlePrefixes[strings.ToLower(strings.TrimSpace(prefix))]
	if !ok {
		return "", "", false
	}
	name := sanitizeName(rawName)
	if name == "" {
		return "", "", false
	}
	return kind, name, true
}

// sanitizeName turns a field label into a safe filename component.
func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	// keep only alphanumeric, dash, underscore
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
