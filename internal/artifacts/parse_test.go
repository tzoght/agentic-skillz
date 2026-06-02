package artifacts_test

import (
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/op"
)

func TestFromItem_ExtractsAllKinds(t *testing.T) {
	item := &op.Item{
		Title: "test",
		Sections: []op.Section{
			{ID: "s1", Label: "Skills"},
			{ID: "s2", Label: "Commands"},
			{ID: "s3", Label: "Rules"},
		},
		Fields: []op.Field{
			{ID: "f1", Label: "my skill", Value: "# My Skill\nDo things.", Section: &op.SectionRef{ID: "s1"}},
			{ID: "f2", Label: "my-cmd", Value: "# Command\n...", Section: &op.SectionRef{ID: "s2"}},
			{ID: "f3", Label: "a rule", Value: "# Rule\n...", Section: &op.SectionRef{ID: "s3"}},
		},
	}

	got := artifacts.FromItem(item)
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
	item := &op.Item{
		Sections: []op.Section{{ID: "s1", Label: "Skills"}},
		Fields: []op.Field{
			{ID: "f1", Label: "empty", Value: "", Section: &op.SectionRef{ID: "s1"}},
			{ID: "f2", Label: "", Value: "content", Section: &op.SectionRef{ID: "s1"}},
		},
	}
	got := artifacts.FromItem(item)
	if len(got) != 0 {
		t.Errorf("expected 0 artifacts, got %d", len(got))
	}
}

func TestFromItem_SectionCaseInsensitive(t *testing.T) {
	item := &op.Item{
		Sections: []op.Section{{ID: "s1", Label: "SKILLS"}},
		Fields: []op.Field{
			{ID: "f1", Label: "test", Value: "# Test", Section: &op.SectionRef{ID: "s1"}},
		},
	}
	got := artifacts.FromItem(item)
	if len(got) != 1 {
		t.Fatalf("expected 1 artifact, got %d", len(got))
	}
	if got[0].Kind != artifacts.KindSkill {
		t.Errorf("expected KindSkill, got %s", got[0].Kind)
	}
}
