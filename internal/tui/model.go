package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/tui/views"
)

type viewMode int

const (
	modeList viewMode = iota
	modeDetail
	modeSearch
)

type tabKind int

const (
	tabSkills tabKind = iota
	tabCommands
	tabRules
	tabCount
)

var tabLabels = [tabCount]string{"Skills", "Commands", "Rules"}
var tabKindMap = [tabCount]artifacts.Kind{
	artifacts.KindSkill, artifacts.KindCommand, artifacts.KindRule,
}

// statusMsg carries a transient status line message.
type statusMsg string

// artifactsLoadedMsg carries freshly-loaded artifacts.
type artifactsLoadedMsg []artifacts.Artifact

var (
	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Padding(0, 1)
	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Padding(0, 1)
	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241")).
				Padding(0, 1)
	helpBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(2)
)

// Model is the root Bubbletea model for skillz shell.
type Model struct {
	cfg        *config.Config
	all        []artifacts.Artifact
	filtered   []artifacts.Artifact
	activeTab  tabKind
	mode       viewMode
	listView   views.ListView
	detailView views.DetailView
	searchView views.SearchView
	width      int
	height     int
	status     string
}

func NewModel(cfg *config.Config, arts []artifacts.Artifact) Model {
	m := Model{
		cfg:        cfg,
		all:        arts,
		activeTab:  tabSkills,
		mode:       modeList,
		searchView: views.NewSearchView(),
	}
	m.filtered = m.filterByTab()
	// sizes will be set on WindowSizeMsg
	m.listView = views.NewListView(m.filtered, 80, 20)
	m.detailView = views.NewDetailView(80, 20)
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		listH := m.height - 5 // status + tabs + help
		m.listView.SetSize(m.width/2, listH)
		m.detailView.SetSize(m.width/2, listH)
		m.searchView = views.NewSearchView()

	case tea.KeyMsg:
		switch m.mode {
		case modeSearch:
			return m.handleSearchKey(msg)
		case modeDetail:
			return m.handleDetailKey(msg)
		default:
			return m.handleListKey(msg)
		}

	case statusMsg:
		m.status = string(msg)

	case artifactsLoadedMsg:
		m.all = []artifacts.Artifact(msg)
		m.filtered = m.filterByTab()
		m.listView.SetItems(m.filtered)
		m.status = fmt.Sprintf("Loaded %d artifacts", len(m.all))
	}

	return m, nil
}

func (m Model) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab":
		m.activeTab = (m.activeTab + 1) % tabCount
		m.filtered = m.filterByTab()
		m.listView.SetItems(m.filtered)
		m.detailView.SetArtifact(nil)
		return m, nil
	case "shift+tab":
		m.activeTab = (m.activeTab + tabCount - 1) % tabCount
		m.filtered = m.filterByTab()
		m.listView.SetItems(m.filtered)
		m.detailView.SetArtifact(nil)
		return m, nil
	case "enter":
		if sel := m.listView.SelectedArtifact(); sel != nil {
			m.detailView.SetArtifact(sel)
			m.mode = modeDetail
		}
		return m, nil
	case "/":
		m.mode = modeSearch
		m.searchView.Activate(m.all)
		return m, nil
	case "?":
		m.status = "Tab=switch kind  Enter=detail  /=search  s=sync  i=install  d=doctor  q=quit"
		return m, nil
	}
	var cmd tea.Cmd
	m.listView, cmd = m.listView.Update(msg)
	// Update detail preview on cursor movement
	if sel := m.listView.SelectedArtifact(); sel != nil {
		m.detailView.SetArtifact(sel)
	}
	return m, cmd
}

func (m Model) handleDetailKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		m.mode = modeList
		m.detailView.SetArtifact(nil)
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchView.Deactivate()
		m.mode = modeList
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "enter":
		results := m.searchView.Results()
		if len(results) > 0 {
			m.filtered = results
			m.listView.SetItems(m.filtered)
			m.status = fmt.Sprintf("%d result(s)", len(results))
		}
		m.searchView.Deactivate()
		m.mode = modeList
		return m, nil
	}
	var cmd tea.Cmd
	m.searchView, cmd = m.searchView.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading…"
	}

	var sections []string

	// Tab bar
	tabs := m.renderTabs()
	sections = append(sections, tabs)

	// Main content
	switch m.mode {
	case modeSearch:
		sections = append(sections, m.searchView.View())
	case modeDetail:
		sections = append(sections, m.detailView.View())
	default:
		// Side-by-side: list | detail
		listPane := m.listView.View()
		detailPane := m.detailView.View()
		row := lipgloss.JoinHorizontal(lipgloss.Top, listPane, detailPane)
		sections = append(sections, row)
	}

	// Status / help bar
	statusLine := m.renderStatus()
	sections = append(sections, statusLine)

	return strings.Join(sections, "\n")
}

func (m Model) renderTabs() string {
	var parts []string
	for i := tabKind(0); i < tabCount; i++ {
		label := tabLabels[i]
		count := m.countByKind(tabKindMap[i])
		full := fmt.Sprintf("%s (%d)", label, count)
		if i == m.activeTab {
			parts = append(parts, activeTabStyle.Render(full))
		} else {
			parts = append(parts, inactiveTabStyle.Render(full))
		}
	}
	bar := strings.Join(parts, " │ ")
	return lipgloss.NewStyle().PaddingLeft(1).Render(bar)
}

func (m Model) renderStatus() string {
	vault := fmt.Sprintf("vault: %s  item: %s", m.cfg.Vault, m.cfg.Item)
	right := statusBarStyle.Render(vault)

	help := "?=help  q=quit"
	left := helpBarStyle.Render(help)

	status := m.status
	if status != "" {
		status = "  " + status
	}

	gap := m.width - lipgloss.Width(right) - lipgloss.Width(left) - len(status)
	if gap < 0 {
		gap = 0
	}
	return left + status + strings.Repeat(" ", gap) + right
}

func (m Model) filterByTab() []artifacts.Artifact {
	kind := tabKindMap[m.activeTab]
	var out []artifacts.Artifact
	for _, a := range m.all {
		if a.Kind == kind {
			out = append(out, a)
		}
	}
	return out
}

func (m Model) countByKind(kind artifacts.Kind) int {
	n := 0
	for _, a := range m.all {
		if a.Kind == kind {
			n++
		}
	}
	return n
}
