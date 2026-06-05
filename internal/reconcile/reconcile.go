package reconcile

import (
	"context"

	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/install"
)

// Source reads canonical artifacts from an external or local system.
type Source interface {
	ID() string
	Name() string
	List(context.Context) ([]artifacts.Artifact, error)
}

// Target represents a local consumer of rendered artifacts.
type Target interface {
	ID() string
	Name() string
	Preview([]artifacts.Artifact) (*Plan, error)
	Apply(*Plan) error
}

// Action describes the smart-rsync operation needed for one artifact.
type Action string

const (
	ActionNone   Action = "none"
	ActionAdd    Action = "add"
	ActionUpdate Action = "update"
	ActionRemove Action = "remove"
)

// Operation is one source-to-local reconciliation decision.
type Operation struct {
	Tool          string `json:"tool"`
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	FullPath      string `json:"fullPath"`
	Action        Action `json:"action"`
	ExpectedHash  string `json:"expectedHash"`
	InstalledHash string `json:"installedHash"`
	ExpectedMD5   string `json:"expectedMd5"`
	InstalledMD5  string `json:"installedMd5"`
}

// Plan contains the local changes needed to match a set of artifacts.
type Plan struct {
	Operations []Operation `json:"operations"`
}

// FromInstallEntries converts install drift entries into a reconcile plan.
func FromInstallEntries(entries []install.Entry) *Plan {
	ops := make([]Operation, 0, len(entries))
	for _, e := range entries {
		action := ActionNone
		switch e.Status {
		case install.OnlyInRepo:
			action = ActionAdd
		case install.Changed:
			action = ActionUpdate
		case install.OnlyInHome:
			action = ActionRemove
		}
		ops = append(ops, Operation{
			Tool:          string(e.Tool),
			Kind:          e.Kind,
			Name:          e.Name,
			Path:          e.Path,
			FullPath:      e.FullPath,
			Action:        action,
			ExpectedHash:  e.ExpectedHash,
			InstalledHash: e.InstalledHash,
			ExpectedMD5:   e.ExpectedMD5,
			InstalledMD5:  e.InstalledMD5,
		})
	}
	return &Plan{Operations: ops}
}

// Counts summarizes plan operations by action.
func (p *Plan) Counts() map[Action]int {
	counts := map[Action]int{}
	if p == nil {
		return counts
	}
	for _, op := range p.Operations {
		counts[op.Action]++
	}
	return counts
}
