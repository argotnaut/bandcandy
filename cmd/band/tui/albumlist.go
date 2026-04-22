package tui

import (
	"bandcandy/bandcandy/cmd/band/types"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type tralbumItem struct {
	types.TralbumInfo
}

func (i tralbumItem) Title() string {
	return i.TralbumInfo.Title
}

func (i tralbumItem) Description() string {
	return i.URL
}
func (i tralbumItem) FilterValue() string { return i.Title() }

/*
A list.Model of tralbumItems
*/
type tralbumList struct {
	list list.Model
}

func (m tralbumList) Init() tea.Cmd {
	return nil
}

func (m tralbumList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m tralbumList) View() string {
	return docStyle.Render(m.list.View())
}
