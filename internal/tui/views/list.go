package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2).Bold(true).Foreground(lipgloss.Color("205"))
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
)

// artifactItem wraps Artifact to satisfy the list.Item interface.
type artifactItem struct {
	a artifacts.Artifact
}

func (i artifactItem) Title() string       { return i.a.Name }
func (i artifactItem) Description() string { return firstLine(i.a.Content) }
func (i artifactItem) FilterValue() string { return i.a.Name + " " + i.a.Content }

// ListView is a filterable list of artifacts for one kind.
type ListView struct {
	list   list.Model
	items  []artifacts.Artifact
	width  int
	height int
}

func NewListView(arts []artifacts.Artifact, width, height int) ListView {
	listItems := make([]list.Item, len(arts))
	for i, a := range arts {
		listItems[i] = artifactItem{a: a}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = selectedItemStyle
	delegate.Styles.SelectedDesc = selectedItemStyle.Copy().Foreground(lipgloss.Color("241"))

	l := list.New(listItems, delegate, width, height)
	l.Title = "Artifacts"
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle
	l.SetShowStatusBar(false)

	return ListView{list: l, items: arts, width: width, height: height}
}

func (lv ListView) Update(msg tea.Msg) (ListView, tea.Cmd) {
	var cmd tea.Cmd
	lv.list, cmd = lv.list.Update(msg)
	return lv, cmd
}

func (lv ListView) View() string {
	return lv.list.View()
}

func (lv ListView) SelectedArtifact() *artifacts.Artifact {
	item := lv.list.SelectedItem()
	if item == nil {
		return nil
	}
	ai, ok := item.(artifactItem)
	if !ok {
		return nil
	}
	return &ai.a
}

func (lv *ListView) SetSize(w, h int) {
	lv.width = w
	lv.height = h
	lv.list.SetSize(w, h)
}

func (lv *ListView) SetItems(arts []artifacts.Artifact) {
	lv.items = arts
	listItems := make([]list.Item, len(arts))
	for i, a := range arts {
		listItems[i] = artifactItem{a: a}
	}
	lv.list.SetItems(listItems)
}

func (lv *ListView) SetTitle(title string) {
	lv.list.Title = title
}

func firstLine(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#")
		line = strings.TrimSpace(line)
		if line != "" {
			// cap at 72 chars
			if len(line) > 72 {
				return line[:69] + "..."
			}
			return line
		}
	}
	return fmt.Sprintf("(no description)")
}
