package validate_test

import (
	"testing"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/validate"
)

func TestValidate_PassesCleanArtifact(t *testing.T) {
	arts := []artifacts.Artifact{
		{Name: "clean", Kind: artifacts.KindSkill, Content: "# Clean Skill\nDoes good things."},
	}
	issues := validate.Validate(arts)
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %+v", issues)
	}
}

func TestValidate_FlagsEmptyContent(t *testing.T) {
	arts := []artifacts.Artifact{
		{Name: "empty", Kind: artifacts.KindRule, Content: ""},
	}
	issues := validate.Validate(arts)
	found := false
	for _, i := range issues {
		if i.Message == "content is empty" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'content is empty' issue")
	}
}

func TestValidate_FlagsNoHeading(t *testing.T) {
	arts := []artifacts.Artifact{
		{Name: "no-heading", Kind: artifacts.KindCommand, Content: "just some text without heading"},
	}
	issues := validate.Validate(arts)
	found := false
	for _, i := range issues {
		if i.Message == "no markdown heading found" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'no markdown heading found' issue")
	}
}

func TestValidate_FlagsSecretPattern(t *testing.T) {
	arts := []artifacts.Artifact{
		{Name: "leaked", Kind: artifacts.KindSkill, Content: "# Leaked\nAPI_KEY=supersecret"},
	}
	issues := validate.Validate(arts)
	found := false
	for _, i := range issues {
		for _, kw := range []string{"api_key", "secret"} {
			if len(i.Message) > 0 && contains(i.Message, kw) {
				found = true
			}
		}
	}
	if !found {
		t.Error("expected secret pattern issue")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsRune(s, substr))
}

func containsRune(s, sub string) bool {
	for i := range s {
		if i+len(sub) <= len(s) && s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
