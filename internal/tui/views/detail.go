package views

import (
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
)

var detailBorder = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("62")).
	Padding(1, 2)

// DetailView renders a single artifact's content as markdown.
type DetailView struct {
	artifact      *artifacts.Artifact
	renderer      *glamour.TermRenderer
	width         int
	height        int
	content       string
	installStatus string
}

func NewDetailView(width, height int) DetailView {
	r, _ := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width-8),
	)
	return DetailView{renderer: r, width: width, height: height}
}

func (dv *DetailView) SetArtifact(a *artifacts.Artifact) {
	dv.artifact = a
	if a == nil {
		dv.content = ""
		dv.installStatus = ""
		return
	}
	rendered, err := dv.renderer.Render(a.Content)
	if err != nil {
		dv.content = a.Content
	} else {
		dv.content = rendered
	}
}

func (dv *DetailView) SetInstallStatus(status string) {
	dv.installStatus = status
}

func (dv *DetailView) SetSize(w, h int) {
	dv.width = w
	dv.height = h
	if dv.renderer != nil {
		r, err := glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(w-8),
		)
		if err == nil {
			dv.renderer = r
			if dv.artifact != nil {
				dv.SetArtifact(dv.artifact)
			}
		}
	}
}

func (dv DetailView) View() string {
	if dv.artifact == nil {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).
			Render("  Select an artifact to preview it.")
	}
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		Render("  " + string(dv.artifact.Kind) + ": " + dv.artifact.Name)

	// Truncate content to fit height
	lines := strings.Split(dv.content, "\n")
	maxLines := dv.height - 6
	if maxLines < 1 {
		maxLines = 10
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines = append(lines, "  ...")
	}

	status := ""
	if dv.installStatus != "" {
		status = "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(dv.installStatus) + "\n"
	}

	return header + status + "\n" + strings.Join(lines, "\n")
}
