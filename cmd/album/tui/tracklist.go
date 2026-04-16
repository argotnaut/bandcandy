package tui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type trackItem struct {
	title, desc string
}

func (i trackItem) Title() string       { return i.title }
func (i trackItem) Description() string { return i.desc }
func (i trackItem) FilterValue() string { return i.title }

type trackList struct {
	list list.Model
}

func (m trackList) Init() tea.Cmd {
	return nil
}

func (m trackList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			// TODO: PlayTrackAtURL()
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m trackList) View() string {
	return docStyle.Render(m.list.View())
}
