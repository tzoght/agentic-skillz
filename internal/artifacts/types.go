package artifacts

// Kind identifies the type of an artifact.
type Kind string

const (
	KindSkill   Kind = "skill"
	KindCommand Kind = "command"
	KindRule    Kind = "rule"
)

var AllKinds = []Kind{KindSkill, KindCommand, KindRule}

// SectionLabel maps each Kind to its 1Password section name.
var SectionLabel = map[Kind]string{
	KindSkill:   "Skills",
	KindCommand: "Commands",
	KindRule:    "Rules",
}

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
