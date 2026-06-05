package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/install"
	skillzsync "github.com/tzoght/agentic-skillz/internal/sync"
	"github.com/tzoght/agentic-skillz/internal/tui/views"
)

type viewMode int

const (
	modeMenu viewMode = iota
	modeList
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

type menuAction string

const (
	actionBrowseSkills   menuAction = "browse-skills"
	actionBrowseCommands menuAction = "browse-commands"
	actionBrowseRules    menuAction = "browse-rules"
	actionSync           menuAction = "sync"
	actionCheckInstalled menuAction = "check-installed"
	actionInstall        menuAction = "install"
	actionSearch         menuAction = "search"
	actionReload         menuAction = "reload"
)

type menuItem struct {
	Key         string
	Label       string
	Description string
	Action      menuAction
}

var menuItems = []menuItem{
	{Key: "1", Label: "Browse skills", Description: "Reusable workflows from skl:* notes", Action: actionBrowseSkills},
	{Key: "2", Label: "Browse commands", Description: "Prompt and CLI actions from cmd:* notes", Action: actionBrowseCommands},
	{Key: "3", Label: "Browse rules", Description: "Persistent guidance from rul:* notes", Action: actionBrowseRules},
	{Key: "4", Label: "Sync from 1Password", Description: "Fetch vault notes and render Claude/Cursor trees", Action: actionSync},
	{Key: "5", Label: "Check installed", Description: "Compare ~/.claude and ~/.cursor using hashes", Action: actionCheckInstalled},
	{Key: "6", Label: "Install to tools", Description: "Copy rendered artifacts into Claude and Cursor", Action: actionInstall},
	{Key: "7", Label: "Search all artifacts", Description: "Regex search across names and markdown", Action: actionSearch},
	{Key: "8", Label: "Reload local artifacts", Description: "Refresh from shared/ without contacting 1Password", Action: actionReload},
}

// statusMsg carries a transient status line message.
type statusMsg string

// artifactsLoadedMsg carries freshly-loaded artifacts.
type artifactsLoadedMsg []artifacts.Artifact

type actionErrMsg struct {
	action string
	err    error
}

type syncDoneMsg struct {
	result *skillzsync.Result
	arts   []artifacts.Artifact
}

type installEntriesMsg struct {
	entries   []install.Entry
	installed bool
}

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
	menuTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			PaddingLeft(2)
	menuKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170"))
	menuDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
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
	installed  []install.Entry
}

func NewModel(cfg *config.Config, arts []artifacts.Artifact) Model {
	m := Model{
		cfg:        cfg,
		all:        arts,
		activeTab:  tabSkills,
		mode:       modeMenu,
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
		case modeMenu:
			return m.handleMenuKey(msg)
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
		m.updateSelectedDetail()

	case syncDoneMsg:
		m.all = msg.arts
		m.filtered = m.filterByTab()
		m.listView.SetItems(m.filtered)
		m.status = fmt.Sprintf("Synced %d artifact(s); %d file(s) changed", len(m.all), msg.result.DriftCount)
		m.updateSelectedDetail()

	case installEntriesMsg:
		m.installed = msg.entries
		m.status = summarizeInstallEntries(msg.entries, msg.installed)
		m.updateSelectedDetail()

	case actionErrMsg:
		m.status = fmt.Sprintf("%s failed: %v", msg.action, msg.err)
	}

	return m, nil
}

func (m Model) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc", "m":
		m.mode = modeMenu
		m.detailView.SetArtifact(nil)
		m.status = "Back to main menu"
		return m, nil
	case "tab":
		m.activeTab = (m.activeTab + 1) % tabCount
		m.enterBrowse(m.activeTab)
		return m, nil
	case "shift+tab":
		m.activeTab = (m.activeTab + tabCount - 1) % tabCount
		m.enterBrowse(m.activeTab)
		return m, nil
	case "enter":
		if sel := m.listView.SelectedArtifact(); sel != nil {
			m.setDetailArtifact(sel)
			m.mode = modeDetail
		}
		return m, nil
	case "/":
		m.mode = modeSearch
		m.searchView.Activate(m.all)
		return m, nil
	case "s":
		m.status = "Syncing from 1Password..."
		return m, m.syncCmd()
	case "i":
		m.status = "Installing into Claude and Cursor..."
		return m, m.installCmd()
	case "d":
		m.status = "Checking installed Claude and Cursor artifacts..."
		return m, m.diffCmd()
	case "r":
		m.status = "Reloading local artifacts..."
		return m, m.reloadCmd()
	case "?":
		m.status = "Enter=detail  Tab=switch kind  /=search  s=sync  d=check  i=install  m=menu"
		return m, nil
	}
	var cmd tea.Cmd
	m.listView, cmd = m.listView.Update(msg)
	// Update detail preview on cursor movement
	if sel := m.listView.SelectedArtifact(); sel != nil {
		m.setDetailArtifact(sel)
	}
	return m, cmd
}

func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "/", "7":
		m.mode = modeSearch
		m.searchView.Activate(m.all)
		return m, nil
	case "s", "4":
		m.status = "Syncing from 1Password..."
		return m, m.syncCmd()
	case "d", "5":
		m.status = "Checking installed Claude and Cursor artifacts..."
		return m, m.diffCmd()
	case "i", "6":
		m.status = "Installing into Claude and Cursor..."
		return m, m.installCmd()
	case "r", "8":
		m.status = "Reloading local artifacts..."
		return m, m.reloadCmd()
	case "1":
		m.enterBrowse(tabSkills)
		return m, nil
	case "2":
		m.enterBrowse(tabCommands)
		return m, nil
	case "3":
		m.enterBrowse(tabRules)
		return m, nil
	case "?":
		m.status = "Choose a number, / to search, or q to quit"
		return m, nil
	}
	return m, nil
}

func (m Model) handleDetailKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		m.mode = modeList
		m.detailView.SetArtifact(nil)
		return m, nil
	case "m":
		m.mode = modeMenu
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
		m.mode = modeMenu
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "enter":
		results := m.searchView.Results()
		if len(results) > 0 {
			m.filtered = results
			m.listView.SetItems(m.filtered)
			m.listView.SetTitle("Search results")
			m.status = fmt.Sprintf("%d result(s)", len(results))
			m.mode = modeList
		} else {
			m.mode = modeMenu
		}
		m.searchView.Deactivate()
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

	// Main content
	switch m.mode {
	case modeMenu:
		sections = append(sections, m.renderMenu())
	case modeSearch:
		sections = append(sections, m.searchView.View())
	case modeDetail:
		sections = append(sections, m.detailView.View())
	default:
		sections = append(sections, m.renderBrowseHeader())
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

func (m Model) renderMenu() string {
	var sb strings.Builder
	sb.WriteString(menuTitleStyle.Render("skillz"))
	sb.WriteString("\n")
	sb.WriteString(menuDescStyle.Render("  Manage agent skills, commands, and rules for Claude and Cursor."))
	sb.WriteString("\n\n")

	for _, item := range menuItems {
		line := fmt.Sprintf("  %s  %-22s %s",
			menuKeyStyle.Render(item.Key+"."),
			item.Label,
			menuDescStyle.Render(item.Description),
		)
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(menuDescStyle.Render("  Shortcuts: / search   s sync   d check installed   i install   r reload   q quit"))
	sb.WriteString("\n\n")
	sb.WriteString(m.renderSummary())
	return sb.String()
}

func (m Model) renderSummary() string {
	var sb strings.Builder
	sb.WriteString(menuDescStyle.Render(fmt.Sprintf("  Local artifacts: %d skills, %d commands, %d rules",
		m.countByKind(artifacts.KindSkill),
		m.countByKind(artifacts.KindCommand),
		m.countByKind(artifacts.KindRule),
	)))
	if len(m.installed) > 0 {
		sb.WriteString("\n")
		sb.WriteString(menuDescStyle.Render("  " + summarizeInstallEntries(m.installed, false)))
	}
	return sb.String()
}

func (m Model) renderBrowseHeader() string {
	return menuDescStyle.Render(fmt.Sprintf("  %s  |  Enter detail  Tab switch kind  m menu  / search", m.currentKindLabel()))
}

func (m Model) renderStatus() string {
	vault := fmt.Sprintf("vault: %s", m.cfg.Vault)
	right := statusBarStyle.Render(vault)

	help := "menu: 1-8  ?=help  q=quit"
	if m.mode != modeMenu {
		help = "m=menu  ?=help  q=quit"
	}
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

func (m *Model) enterBrowse(tab tabKind) {
	m.activeTab = tab
	m.mode = modeList
	m.filtered = m.filterByTab()
	m.listView.SetItems(m.filtered)
	m.listView.SetTitle(m.currentKindLabel())
	m.detailView.SetArtifact(nil)
	m.status = fmt.Sprintf("Browsing %s", strings.ToLower(tabLabels[tab]))
}

func (m Model) currentKindLabel() string {
	return fmt.Sprintf("%s (%d)", tabLabels[m.activeTab], m.countByKind(tabKindMap[m.activeTab]))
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

func (m Model) syncCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		s := skillzsync.New(cfg)
		result, err := s.Sync(false, cfg.Tools)
		if err != nil {
			return actionErrMsg{action: "sync", err: err}
		}
		arts, err := artifacts.LoadFromDisk(cfg.RepoDir)
		if err != nil {
			return actionErrMsg{action: "reload after sync", err: err}
		}
		return syncDoneMsg{result: result, arts: arts}
	}
}

func (m Model) installCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		inst := install.New(cfg)
		entries, err := inst.Install(false, false, cfg.Tools)
		if err != nil {
			return actionErrMsg{action: "install", err: err}
		}
		return installEntriesMsg{entries: entries, installed: true}
	}
}

func (m Model) diffCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		inst := install.New(cfg)
		entries, err := inst.Diff(cfg.Tools)
		if err != nil {
			return actionErrMsg{action: "check installed", err: err}
		}
		return installEntriesMsg{entries: entries}
	}
}

func (m Model) reloadCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		arts, err := artifacts.LoadFromDisk(cfg.RepoDir)
		if err != nil {
			return actionErrMsg{action: "reload", err: err}
		}
		return artifactsLoadedMsg(arts)
	}
}

func (m *Model) updateSelectedDetail() {
	if sel := m.listView.SelectedArtifact(); sel != nil {
		m.setDetailArtifact(sel)
	}
}

func (m *Model) setDetailArtifact(a *artifacts.Artifact) {
	m.detailView.SetArtifact(a)
	m.detailView.SetInstallStatus(m.installStatusFor(a))
}

func (m Model) installStatusFor(a *artifacts.Artifact) string {
	if a == nil {
		return ""
	}
	if len(m.installed) == 0 {
		return "Install status: press d to check Claude/Cursor, i to install."
	}
	var lines []string
	for _, tool := range m.cfg.Tools {
		line := fmt.Sprintf("%s: missing", tool)
		for _, e := range m.installed {
			if e.Tool == tool && e.Kind == string(a.Kind) && e.Name == a.Name {
				line = fmt.Sprintf("%s: %s expected=%s installed=%s", tool, e.Status, shortHash(e.ExpectedHash), shortHash(e.InstalledHash))
				break
			}
		}
		lines = append(lines, line)
	}
	return "Install status: " + strings.Join(lines, "  ")
}

func summarizeInstallEntries(entries []install.Entry, installed bool) string {
	counts := map[install.DriftStatus]int{}
	for _, e := range entries {
		counts[e.Status]++
	}
	prefix := "Installed check"
	if installed {
		prefix = "Install complete"
	}
	return fmt.Sprintf("%s: %d in sync, %d missing, %d changed, %d extra",
		prefix,
		counts[install.InSync],
		counts[install.OnlyInRepo],
		counts[install.Changed],
		counts[install.OnlyInHome],
	)
}

func shortHash(hash string) string {
	if hash == "" {
		return "-"
	}
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}
