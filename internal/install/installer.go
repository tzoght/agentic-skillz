package install

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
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
	Tool          config.Tool
	Kind          string
	Name          string
	Path          string
	FullPath      string
	Status        DriftStatus
	ExpectedHash  string
	InstalledHash string
	ExpectedMD5   string
	InstalledMD5  string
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

		repoFiles, err := listArtifactFiles(tool, repoNative)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}

		for rel, content := range repoFiles {
			dst := filepath.Join(homeNative, rel)
			existing, readErr := os.ReadFile(dst)
			expectedHash := artifacts.HashString(content)
			expectedMD5 := artifacts.MD5String(content)
			installedHash := ""
			installedMD5 := ""

			status := OnlyInRepo
			if readErr == nil {
				installedHash = artifacts.HashString(string(existing))
				installedMD5 = artifacts.MD5String(string(existing))
				if installedHash == expectedHash {
					status = InSync
				} else {
					status = Changed
				}
			}

			entries = append(entries, Entry{
				Tool:          tool,
				Kind:          kindFromPath(rel),
				Name:          nameFromPath(rel),
				Path:          rel,
				FullPath:      dst,
				Status:        status,
				ExpectedHash:  expectedHash,
				InstalledHash: installedHash,
				ExpectedMD5:   expectedMD5,
				InstalledMD5:  installedMD5,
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
			homeFiles, err := listArtifactFiles(tool, homeNative)
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
			for rel, content := range homeFiles {
				if _, inRepo := repoFiles[rel]; !inRepo {
					installedHash := artifacts.HashString(content)
					installedMD5 := artifacts.MD5String(content)
					entries = append(entries, Entry{
						Tool:          tool,
						Kind:          kindFromPath(rel),
						Name:          nameFromPath(rel),
						Path:          rel,
						FullPath:      filepath.Join(homeNative, rel),
						Status:        OnlyInHome,
						InstalledHash: installedHash,
						InstalledMD5:  installedMD5,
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
	return inst.Install(true, false, tools)
}

func listArtifactFiles(tool config.Tool, dir string) (map[string]string, error) {
	result := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if d.IsDir() {
			if rel != "." && !supportedArtifactPath(tool, rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if !supportedArtifactPath(tool, rel) {
			return nil
		}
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
	if len(parts) == 0 {
		return ""
	}
	switch parts[0] {
	case "skills":
		return string(artifacts.KindSkill)
	case "commands":
		return string(artifacts.KindCommand)
	case "rules":
		return string(artifacts.KindRule)
	default:
		return parts[0]
	}
}

func supportedArtifactPath(tool config.Tool, rel string) bool {
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) == 0 {
		return false
	}
	switch parts[0] {
	case "skills", "commands", "rules":
	default:
		return false
	}
	kind := artifacts.Kind(kindFromPath(rel))
	return artifacts.SupportedByTool(tool, kind)
}

func nameFromPath(rel string) string {
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) >= 3 && parts[0] == "skills" && parts[len(parts)-1] == "SKILL.md" {
		return parts[1]
	}
	base := filepath.Base(rel)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
