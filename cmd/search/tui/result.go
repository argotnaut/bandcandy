package tui

import (
	searchTypes "bandcandy/bandcandy/cmd/search/types"
	"bandcandy/bandcandy/core"
	"fmt"
	"os"
	"strings"

	"github.com/argotnaut/vanitea/imageview"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ResultModel struct {
	searchTypes.Result
	image imageview.ImageViewModel
}

/*
Returns an initialized ResultModel from the given searchTypes.Result
*/
func NewResultModel(input searchTypes.Result) (output ResultModel) {
	imageBytes, _ := core.GetBytesFromURL(input.ArtURL)
	output.image = imageview.NewImageViewModelFromBytes(imageBytes)
	return output
}

func (m ResultModel) Init() tea.Cmd {
	return m.image.Init()
}

func (m ResultModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// switch msg := msg.(type) {
	// case tea.KeyMsg:
	// 	switch msg.String() {
	// 	case "enter":
	// 		selectedListItem := m.tracks.list.SelectedItem()
	// 		selectedTrack, _ := selectedListItem.(trackItem)
	// 		url, err := albumTypes.TrackInfo(selectedTrack).GetFileLink()
	// 		if err != nil {
	// 			panic(err)
	// 		}
	// 		client, err := playCmd.PlayTrackAtURL(url)
	// 		if err != nil {
	// 			panic(fmt.Errorf("error playing track at URL '%s': %e", url, err))
	// 		}
	// 		playerModel, err := playCmd.NewRPCPlayerComponent(client)
	// 		if err != nil {
	// 			panic(err)
	// 		}
	// 		navshell.GetNavShell().Navstack.Push(navstack.NavigationItem{
	// 			Title: selectedTrack.Title(),
	// 			Model: playerModel,
	// 		})
	// 	}
	// }

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		fmt.Fprintf(os.Stderr, "result.go: Update(): msg size: %+v\n", msg)
	}

	newImageModel, cmd := m.image.Update(msg)
	m.image, _ = newImageModel.(imageview.ImageViewModel)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m ResultModel) View() string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.image.View(),
		lipgloss.JoinVertical(
			lipgloss.Left,
			lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#860dff")).
				Render(
					m.Heading,
				),
			m.Subheading,
			lipgloss.NewStyle().
				Italic(true).
				Foreground(lipgloss.Color("#9c9c9c")).
				Render(
					m.Detail,
				),
			string(m.Type),
			"Tags: "+strings.Join(m.Tags, ","),
			m.ItemURL,
		),
	)
}
