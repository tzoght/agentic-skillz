package artifacts

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"

	"github.com/tzoght/agentic-skillz/internal/config"
)

// Kind identifies the type of an artifact.
type Kind string

const (
	KindSkill   Kind = "skill"
	KindCommand Kind = "command"
	KindRule    Kind = "rule"
)

var AllKinds = []Kind{KindSkill, KindCommand, KindRule}

// Artifact is a single skill, command, or rule fetched from the vault or read from disk.
type Artifact struct {
	Name    string
	Kind    Kind
	Content string // raw markdown, no frontmatter
}

// SharedPath returns the relative path under shared/ for this artifact.
func (a *Artifact) SharedPath() string {
	return "shared/" + string(a.Kind) + "s/" + a.Name + ".md"
}

// ContentHash identifies the logical artifact independent of tool-specific rendering.
func (a *Artifact) ContentHash() string {
	return HashString(a.Content)
}

// RenderedHash identifies the exact bytes expected for a specific tool install.
func (a *Artifact) RenderedHash(tool config.Tool) string {
	return HashString(a.Render(tool))
}

// ContentMD5 is a fast, non-security fingerprint for sync/drift UI comparisons.
func (a *Artifact) ContentMD5() string {
	return MD5String(a.Content)
}

// RenderedMD5 is a fast fingerprint of the exact rendered bytes for a tool.
func (a *Artifact) RenderedMD5(tool config.Tool) string {
	return MD5String(a.Render(tool))
}

// HashString returns the hex-encoded SHA-256 hash of s.
func HashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// MD5String returns the hex-encoded MD5 fingerprint of s.
func MD5String(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}
