package op

import "strings"

// Item mirrors the JSON returned by `op item get --format json`.
type Item struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Sections []Section `json:"sections"`
	Fields   []Field   `json:"fields"`
}

// Section is a named group of fields inside a 1Password item.
type Section struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Field is a single key/value pair inside an item, optionally tied to a section.
type Field struct {
	ID      string      `json:"id"`
	Label   string      `json:"label"`
	Value   string      `json:"value"`
	Section *SectionRef `json:"section,omitempty"`
}

// SectionRef links a field to its parent section by ID.
type SectionRef struct {
	ID string `json:"id"`
}

// SectionByID returns the Section with the given ID, or nil.
func (item *Item) SectionByID(id string) *Section {
	for i := range item.Sections {
		if item.Sections[i].ID == id {
			return &item.Sections[i]
		}
	}
	return nil
}

// FieldsInSection returns all fields belonging to the named section (case-insensitive).
func (item *Item) FieldsInSection(sectionLabel string) []Field {
	// Build id→label map
	idToLabel := make(map[string]string, len(item.Sections))
	for _, s := range item.Sections {
		idToLabel[s.ID] = s.Label
	}

	var out []Field
	for _, f := range item.Fields {
		if f.Section == nil {
			continue
		}
		label, ok := idToLabel[f.Section.ID]
		if ok && strings.EqualFold(label, sectionLabel) {
			out = append(out, f)
		}
	}
	return out
}
