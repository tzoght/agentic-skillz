package install

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/config"
)

// DriftStatus describes the relationship between a repo file and its home counterpart.
type DriftStatus string

const (
	InSync     DriftStatus = "in_sync"
	OnlyInRepo DriftStatus = "only_in_repo"
	OnlyInHome DriftStatus = "only_in_home"
	Changed    DriftStatus = "changed"
)

// Entry is one artifact as seen by install/installed.
type Entry struct {
	Tool   config.Tool
	Kind   string
	Name   string
	Status DriftStatus
}

// Installer copies native trees from the repo into ~/.<tool>/.
type Installer struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Installer {
	return &Installer{cfg: cfg}
}

// Install copies .<tool>/ → ~/.<tool>/. If dryRun, only returns what would change.
// If noPrune, home files absent from the repo are left in place.
func (inst *Installer) Install(dryRun, noPrune bool, tools []config.Tool) ([]Entry, error) {
	var entries []Entry
	for _, tool := range tools {
		repoNative := filepath.Join(inst.cfg.RepoDir, "."+string(tool))
		homeNative := inst.cfg.HomeDir(tool)

		repoFiles, err := listFiles(repoNative)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}

		for rel, content := range repoFiles {
			dst := filepath.Join(homeNative, rel)
			existing, readErr := os.ReadFile(dst)

			status := OnlyInRepo
			if readErr == nil {
				if string(existing) == content {
					status = InSync
				} else {
					status = Changed
				}
			}

			entries = append(entries, Entry{
				Tool:   tool,
				Kind:   kindFromPath(rel),
				Name:   nameFromPath(rel),
				Status: status,
			})

			if !dryRun && status != InSync {
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					return nil, err
				}
				if err := copyFile(dst, content); err != nil {
					return nil, fmt.Errorf("install %s: %w", dst, err)
				}
			}
		}

		if !noPrune {
			homeFiles, err := listFiles(homeNative)
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
			for rel := range homeFiles {
				if _, inRepo := repoFiles[rel]; !inRepo {
					entries = append(entries, Entry{
						Tool:   tool,
						Kind:   kindFromPath(rel),
						Name:   nameFromPath(rel),
						Status: OnlyInHome,
					})
					if !dryRun {
						_ = os.Remove(filepath.Join(homeNative, rel))
					}
				}
			}
		}
	}
	return entries, nil
}

// Diff returns the drift status without writing anything.
func (inst *Installer) Diff(tools []config.Tool) ([]Entry, error) {
	return inst.Install(true, true, tools)
}

func listFiles(dir string) (map[string]string, error) {
	result := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		result[rel] = string(data)
		return nil
	})
	return result, err
}

func copyFile(dst, content string) error {
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fs.FileMode(0o644))
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, content)
	f.Close()
	return err
}

func kindFromPath(rel string) string {
	parts := strings.SplitN(rel, string(filepath.Separator), 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

func nameFromPath(rel string) string {
	base := filepath.Base(rel)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
