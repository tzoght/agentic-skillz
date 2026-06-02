package artifacts

import (
	"strings"

	"github.com/tzoght/agentic-skillz/internal/op"
)

// FromItem extracts all artifacts from a 1Password item.
// Each field in the Skills/Commands/Rules sections becomes one Artifact.
func FromItem(item *op.Item) []Artifact {
	var all []Artifact
	for _, kind := range AllKinds {
		sectionLabel := SectionLabel[kind]
		for _, field := range item.FieldsInSection(sectionLabel) {
			name := sanitizeName(field.Label)
			if name == "" || field.Value == "" {
				continue
			}
			all = append(all, Artifact{
				Name:    name,
				Kind:    kind,
				Content: field.Value,
			})
		}
	}
	return all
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
