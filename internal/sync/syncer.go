package sync

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/op"
)

// Change describes a single file that would be (or was) written.
type Change struct {
	Path   string
	Status ChangeStatus
}

type ChangeStatus string

const (
	StatusNew       ChangeStatus = "new"
	StatusModified  ChangeStatus = "modified"
	StatusUnchanged ChangeStatus = "unchanged"
)

// Result holds the outcome of a sync run.
type Result struct {
	Changes    []Change
	Skipped    []string // artifact names excluded by overrides
	DriftCount int      // number of new+modified changes
}

func (r *Result) HasDrift() bool { return r.DriftCount > 0 }

// Syncer orchestrates fetch→write→render.
type Syncer struct {
	cfg    *config.Config
	client *op.Client
}

func New(cfg *config.Config) *Syncer {
	return &Syncer{
		cfg:    cfg,
		client: op.NewClient(cfg.Vault, cfg.Item),
	}
}

// Sync fetches from 1Password, writes shared/, and renders native trees.
// If dryRun is true, no files are written and the returned Result shows what would change.
func (s *Syncer) Sync(dryRun bool, tools []config.Tool) (*Result, error) {
	items, err := s.client.GetSecureNotes()
	if err != nil {
		return nil, fmt.Errorf("fetch from 1Password: %w", err)
	}

	fetched := artifacts.FromItems(items)
	result := &Result{}

	// Phase 1: write shared/
	for _, a := range fetched {
		ch, err := s.writeShared(&a, dryRun)
		if err != nil {
			return nil, err
		}
		result.Changes = append(result.Changes, ch)
		if ch.Status != StatusUnchanged {
			result.DriftCount++
		}
	}

	// Phase 2: render native trees per tool
	disabled := s.loadDisabled()
	for _, tool := range tools {
		for _, a := range fetched {
			if !artifacts.SupportedByTool(tool, a.Kind) {
				continue
			}
			key := fmt.Sprintf("%s/%s", a.Kind, a.Name)
			toolKey := fmt.Sprintf("%s/%s/%s", tool, a.Kind, a.Name)
			if disabled[key] || disabled[toolKey] {
				result.Skipped = append(result.Skipped, fmt.Sprintf("[%s] %s:%s", tool, a.Kind, a.Name))
				continue
			}
			ch, err := s.writeNative(&a, tool, dryRun)
			if err != nil {
				return nil, err
			}
			result.Changes = append(result.Changes, ch)
			if ch.Status != StatusUnchanged {
				result.DriftCount++
			}
		}
	}

	return result, nil
}

func (s *Syncer) writeShared(a *artifacts.Artifact, dryRun bool) (Change, error) {
	path := filepath.Join(s.cfg.RepoDir, a.SharedPath())
	return s.writeFile(path, a.Content, dryRun)
}

func (s *Syncer) writeNative(a *artifacts.Artifact, tool config.Tool, dryRun bool) (Change, error) {
	rel := a.NativePath(tool)
	if rel == "" {
		return Change{Status: StatusUnchanged}, nil
	}
	path := filepath.Join(s.cfg.RepoDir, rel)
	return s.writeFile(path, a.Render(tool), dryRun)
}

func (s *Syncer) writeFile(path, content string, dryRun bool) (Change, error) {
	existing, err := os.ReadFile(path)
	status := StatusNew
	if err == nil {
		if string(existing) == content {
			status = StatusUnchanged
		} else {
			status = StatusModified
		}
	}

	if !dryRun && status != StatusUnchanged {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return Change{}, err
		}
		if err := os.WriteFile(path, []byte(content), fs.FileMode(0o644)); err != nil {
			return Change{}, fmt.Errorf("write %s: %w", path, err)
		}
	}

	rel, _ := filepath.Rel(s.cfg.RepoDir, path)
	return Change{Path: rel, Status: status}, nil
}

// loadDisabled reads overrides/<tool>/disabled.yaml for all tools and returns
// a set of "kind/name" and "tool/kind/name" keys that should be skipped.
func (s *Syncer) loadDisabled() map[string]bool {
	disabled := make(map[string]bool)
	for _, tool := range config.AllTools {
		path := filepath.Join(s.cfg.RepoDir, "overrides", string(tool), "disabled.yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			line = strings.TrimPrefix(line, "- ")
			if line != "" && !strings.HasPrefix(line, "#") {
				disabled[fmt.Sprintf("%s/%s", tool, line)] = true
				disabled[line] = true
			}
		}
	}
	return disabled
}
