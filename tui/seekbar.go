package player

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	DEFAULT_FORWARD_INTERVAL_SEC  = 30
	DEFAULT_BACKWARD_INTERVAL_SEC = 15
)

type KeyMap struct {
	PlayPause key.Binding
	Forward   key.Binding
	Backward  key.Binding
	Rewind    key.Binding
	End       key.Binding
}

func formatKeyString(input string) string {
	const SEPERATOR = "+"
	keys := strings.Split(input, SEPERATOR)
	var formattedKeys []string
	for _, key := range keys {
		formattedKey := lipgloss.NewStyle().Bold(true).Render(key)
		formattedKeys = append(formattedKeys, formattedKey)
	}
	return strings.Join(formattedKeys, SEPERATOR)
}

func (k KeyMap) HelpString() string {
	backwardHelp := formatKeyString(k.Backward.Help().Key) + " - " + k.Backward.Help().Desc
	playPauseHelp := formatKeyString(k.PlayPause.Help().Key) + " - " + k.PlayPause.Help().Desc
	forwardHelp := formatKeyString(k.Forward.Help().Key) + " - " + k.Forward.Help().Desc
	return strings.Join([]string{
		backwardHelp,
		playPauseHelp,
		forwardHelp,
	}, "   ")

}

type SeekBar struct {
	TotalDuration    func() time.Duration
	CurrentTime      func() time.Duration
	PlayPause        func()
	SetPosition      func(time.Duration)
	Rewind           func()
	Stop             func()
	ForwardInterval  time.Duration
	BackwardInterval time.Duration
	KeyMap           KeyMap
	style            lipgloss.Style
	size             tea.WindowSizeMsg
	padding          tea.WindowSizeMsg
}

func (s SeekBar) NewDefaultKeyMap() KeyMap {
	return KeyMap{
		PlayPause: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "play-pause"),
		),
		Forward: key.NewBinding(
			key.WithKeys("alt+f"),
			key.WithHelp("alt+f", fmt.Sprintf("forward %s", s.ForwardInterval.String())),
		),
		Backward: key.NewBinding(
			key.WithKeys("alt+b"),
			key.WithHelp("alt+b", fmt.Sprintf("backward %s", s.BackwardInterval.String())),
		),
		Rewind: key.NewBinding(
			key.WithKeys("ctrl+b"),
			key.WithHelp("ctrl+b", "jump to start"),
		),
		End: key.NewBinding(
			key.WithKeys("ctrl+f"),
			key.WithHelp("ctrl+f", "jump to end"),
		),
	}
}

func NewSeekBar(totalDuration func() time.Duration, currentTime func() time.Duration) SeekBar {
	output := SeekBar{
		TotalDuration:    totalDuration,
		CurrentTime:      currentTime,
		ForwardInterval:  time.Duration(DEFAULT_FORWARD_INTERVAL_SEC * time.Second),
		BackwardInterval: time.Duration(DEFAULT_BACKWARD_INTERVAL_SEC * time.Second),
		style:            lipgloss.DefaultRenderer().NewStyle(),
	}
	output.KeyMap = output.NewDefaultKeyMap()
	output.padding = tea.WindowSizeMsg{
		Width:  1,
		Height: 1,
	}
	output.size = tea.WindowSizeMsg{
		Width:  50,
		Height: 20,
	}
	return output
}

func (m SeekBar) WithPadding(padding tea.WindowSizeMsg) SeekBar {
	m.padding = padding
	return m
}

func (m *SeekBar) handleSelectionKey(msg tea.KeyMsg) {
	switch {
	case key.Matches(msg, m.KeyMap.PlayPause):
		m.PlayPause()
	case key.Matches(msg, m.KeyMap.Forward):
		m.SetPosition(m.CurrentTime() + m.ForwardInterval)
	case key.Matches(msg, m.KeyMap.Backward):
		m.SetPosition(m.CurrentTime() - m.BackwardInterval)
	case key.Matches(msg, m.KeyMap.Rewind):
		m.Rewind()
	case key.Matches(msg, m.KeyMap.End):
		m.Stop()
	}
}

func (m SeekBar) Init() tea.Cmd {
	return nil
}

func (m SeekBar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = msg
	case tea.KeyMsg:
		m.handleSelectionKey(msg)
	}
	return m, nil
}

func (m SeekBar) View() string {
	seekBarWidth := m.size.Width - m.padding.Width*2
	currentTime := m.CurrentTime()
	duration := m.TotalDuration()
	playedPercent := float64(currentTime) / float64(duration)
	currentTimeString := currentTime.Round(time.Second).String()
	durationString := time.Duration(max(0, int(duration-currentTime))).Round(time.Second).String()
	playedSectionLength := int(float64(seekBarWidth) * playedPercent)
	spaceBetween := strings.Repeat(
		" ",
		seekBarWidth-(len(currentTimeString)+len(durationString)),
	)
	seekBarString := currentTimeString + spaceBetween + durationString
	playedSection := seekBarString[:playedSectionLength]
	unplayedSection := seekBarString[playedSectionLength:]
	renderedSeekBar := lipgloss.NewStyle().Padding(
		m.padding.Height,
		m.padding.Width,
	).Render(
		m.style.Reverse(true).Render(playedSection) +
			m.style.Render(unplayedSection),
	)
	return lipgloss.JoinVertical(
		lipgloss.Center,
		renderedSeekBar,
		m.KeyMap.HelpString(),
	)
}
