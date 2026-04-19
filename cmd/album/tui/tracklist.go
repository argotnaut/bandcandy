package tui

import (
	"bandcandy/bandcandy/cmd/album/types"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type trackItem types.TrackInfo

// Returns the title and number of the track
func (i trackItem) Title() string {
	return fmt.Sprintf("%d - %s", i.TrackNum, types.TrackInfo(i).Title)
}

// Returns the duration of the track as a string
func (i trackItem) Description() string {
	timeFormat := "04:05"
	if i.Duration.Hours() > 1 {
		timeFormat = "15:04:05"
	}
	return time.Unix(0, 0).UTC().Add(i.Duration).Format(timeFormat)
}
func (i trackItem) FilterValue() string { return i.Title() }

/*
A list.Model of trackItems
*/
type trackList struct {
	list list.Model
}

func (m trackList) Init() tea.Cmd {
	return nil
}

func (m trackList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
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
