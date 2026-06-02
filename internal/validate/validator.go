package validate

import (
	"fmt"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
)

// Issue is a single validation finding.
type Issue struct {
	Artifact string
	Message  string
}

// Validate checks all artifacts loaded from disk and returns any issues found.
func Validate(all []artifacts.Artifact) []Issue {
	var issues []Issue
	for _, a := range all {
		issues = append(issues, checkArtifact(a)...)
	}
	return issues
}

func checkArtifact(a artifacts.Artifact) []Issue {
	var issues []Issue
	ref := fmt.Sprintf("%s:%s", a.Kind, a.Name)

	if strings.TrimSpace(a.Content) == "" {
		issues = append(issues, Issue{Artifact: ref, Message: "content is empty"})
	}

	// Must have at least one heading
	if !strings.Contains(a.Content, "#") {
		issues = append(issues, Issue{Artifact: ref, Message: "no markdown heading found"})
	}

	// Scan for common secret patterns
	for _, pattern := range secretPatterns {
		if strings.Contains(strings.ToLower(a.Content), pattern) {
			issues = append(issues, Issue{
				Artifact: ref,
				Message:  fmt.Sprintf("possible secret pattern found: %q", pattern),
			})
		}
	}

	return issues
}

var secretPatterns = []string{
	"api_key",
	"apikey",
	"secret_key",
	"password=",
	"passwd=",
	"token=",
	"-----begin",
}
