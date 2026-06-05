package op

import "strings"

// ListedItem mirrors entries returned by `op item list --format json`.
type ListedItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
}

type Vault struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Item mirrors the JSON returned by `op item get --format json`.
type Item struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Category   string    `json:"category"`
	NotesPlain string    `json:"notesPlain"`
	Sections   []Section `json:"sections"`
	Fields     []Field   `json:"fields"`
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
	Type    string      `json:"type"`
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

// NoteContent returns the Secure Note body across known 1Password JSON shapes.
func (item *Item) NoteContent() string {
	if item.NotesPlain != "" {
		return item.NotesPlain
	}
	for _, f := range item.Fields {
		label := strings.ToLower(strings.TrimSpace(f.Label))
		id := strings.ToLower(strings.TrimSpace(f.ID))
		typ := strings.ToLower(strings.TrimSpace(f.Type))
		if label == "notes" || label == "note" || id == "notesplain" || typ == "notesplain" {
			return f.Value
		}
	}
	return ""
}
