package views

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
)

var searchStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("205")).
	Bold(true)

// SearchView provides a regex search over artifact content.
type SearchView struct {
	input   textinput.Model
	results []artifacts.Artifact
	all     []artifacts.Artifact
	err     string
	active  bool
}

func NewSearchView() SearchView {
	ti := textinput.New()
	ti.Placeholder = "regex pattern…"
	ti.CharLimit = 128
	ti.Width = 40

	return SearchView{input: ti}
}

func (sv *SearchView) Activate(all []artifacts.Artifact) {
	sv.all = all
	sv.results = nil
	sv.err = ""
	sv.active = true
	sv.input.SetValue("")
	sv.input.Focus()
}

func (sv *SearchView) Deactivate() {
	sv.active = false
	sv.input.Blur()
}

func (sv SearchView) IsActive() bool                { return sv.active }
func (sv SearchView) Results() []artifacts.Artifact { return sv.results }

func (sv SearchView) Update(msg tea.Msg) (SearchView, tea.Cmd) {
	var cmd tea.Cmd
	sv.input, cmd = sv.input.Update(msg)
	sv.runSearch()
	return sv, cmd
}

func (sv *SearchView) runSearch() {
	pattern := strings.TrimSpace(sv.input.Value())
	if pattern == "" {
		sv.results = nil
		sv.err = ""
		return
	}
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		sv.err = "invalid regex: " + err.Error()
		sv.results = nil
		return
	}
	sv.err = ""
	sv.results = nil
	for _, a := range sv.all {
		if re.MatchString(a.Name) || re.MatchString(a.Content) {
			sv.results = append(sv.results, a)
		}
	}
}

func (sv SearchView) View() string {
	var sb strings.Builder
	sb.WriteString(searchStyle.Render("  Search: "))
	sb.WriteString(sv.input.View())
	sb.WriteString("\n\n")
	if sv.err != "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("  " + sv.err))
		sb.WriteString("\n")
		return sb.String()
	}
	if sv.input.Value() == "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  Type a regex to search all artifacts."))
		return sb.String()
	}
	if len(sv.results) == 0 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  No matches found."))
		return sb.String()
	}
	for _, a := range sv.results {
		line := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Render(string(a.Kind)) +
			"  " + a.Name
		sb.WriteString("  " + line + "\n")
	}
	return sb.String()
}
