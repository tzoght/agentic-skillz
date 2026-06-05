package artifacts_test

import (
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/op"
)

func TestFromItem_ExtractsAllKinds(t *testing.T) {
	items := []op.Item{
		{Title: "skl:my skill", NotesPlain: "# My Skill\nDo things."},
		{Title: "cmd:my-cmd", NotesPlain: "# Command\n..."},
		{Title: "rul:a rule", NotesPlain: "# Rule\n..."},
	}

	got := artifacts.FromItems(items)
	if len(got) != 3 {
		t.Fatalf("expected 3 artifacts, got %d", len(got))
	}

	byName := make(map[string]artifacts.Artifact)
	for _, a := range got {
		byName[a.Name] = a
	}

	if a, ok := byName["my-skill"]; !ok || a.Kind != artifacts.KindSkill {
		t.Errorf("expected skill 'my-skill', got %+v", byName)
	}
	if a, ok := byName["my-cmd"]; !ok || a.Kind != artifacts.KindCommand {
		t.Errorf("expected command 'my-cmd', got %+v", byName)
	}
	if a, ok := byName["a-rule"]; !ok || a.Kind != artifacts.KindRule {
		t.Errorf("expected rule 'a-rule', got %+v", byName)
	}
}

func TestFromItem_SkipsEmptyFields(t *testing.T) {
	items := []op.Item{
		{Title: "skl:empty", NotesPlain: ""},
		{Title: "note", NotesPlain: "# Ignore me"},
		{Title: "cmd:", NotesPlain: "# Empty name"},
	}
	got := artifacts.FromItems(items)
	if len(got) != 0 {
		t.Errorf("expected 0 artifacts, got %d", len(got))
	}
}

func TestFromItem_SectionCaseInsensitive(t *testing.T) {
	item := &op.Item{
		Title:  "SKL:Test Skill",
		Fields: []op.Field{{ID: "notesPlain", Label: "notes", Value: "# Test"}},
	}
	got, ok := artifacts.FromItem(item)
	if !ok {
		t.Fatal("expected artifact")
	}
	if got.Kind != artifacts.KindSkill || got.Name != "test-skill" || got.Content != "# Test" {
		t.Errorf("unexpected artifact: %+v", got)
	}
}

func TestKindAndNameFromTitle(t *testing.T) {
	kind, name, ok := artifacts.KindAndNameFromTitle("cmd:Run Tests!")
	if !ok {
		t.Fatal("expected title to parse")
	}
	if kind != artifacts.KindCommand || name != "run-tests" {
		t.Errorf("unexpected parse: kind=%s name=%s", kind, name)
	}
}
