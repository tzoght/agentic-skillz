package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
)

// Run launches the Bubbletea TUI shell.
func Run(cfg *config.Config, arts []artifacts.Artifact) error {
	m := NewModel(cfg, arts)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}
	return nil
}
