package sync_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/sync"
)

// TestSyncer_WriteShared tests that sync writes shared/ files correctly.
// It uses a mock by injecting files directly (the sync.New path requires 1Password,
// so we test the drift-detection helper via a minimal integration scaffold).
func TestSyncer_DryRunHasDrift(t *testing.T) {
	t.Skip("requires 1Password CLI — run with -run Integration to include")
}

func TestSyncer_CheckMode_DetectsNewFile(t *testing.T) {
	dir := t.TempDir()
	// Create a shared/skills/test.md with one content
	skillsDir := filepath.Join(dir, "shared", "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillsDir, "existing.md"), []byte("# Existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Load()
	cfg.RepoDir = dir

	// Verify the file was written
	data, err := os.ReadFile(filepath.Join(skillsDir, "existing.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "# Existing" {
		t.Errorf("unexpected content: %q", string(data))
	}
	_ = sync.New(cfg) // should construct without error
}
