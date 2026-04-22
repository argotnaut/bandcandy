package tui

import (
	"bandcandy/bandcandy/cmd/album"
	albumTUI "bandcandy/bandcandy/cmd/album/tui"
	bandTypes "bandcandy/bandcandy/cmd/band/types"
	playCmd "bandcandy/bandcandy/cmd/play"
	"bandcandy/bandcandy/core"
	"fmt"
	"net/url"
	"os"
	"path"

	con "github.com/argotnaut/vanitea/container"
	iv "github.com/argotnaut/vanitea/imageview"
	lc "github.com/argotnaut/vanitea/linearcontainer"
	"github.com/argotnaut/vanitea/navshell"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
)

/*
The tea.Model for the tralbum page TUI
*/
type BandModel struct {
	tralbums  tralbumList              // the list.Model for the list of tralbums
	container *lc.LinearContainerModel // the container for the tralbumlist and the album art components
	band      bandTypes.BandInfo       // the band tralbumlist and metadata
}

/*
Returns a BandModel initialized from the given TralbumInfo
*/
func NewBandModel(input bandTypes.BandInfo) (output BandModel) {
	var tralbumListItems []list.Item
	for _, tralbum := range input.Tralbums {
		tralbumListItems = append(tralbumListItems, tralbumItem{tralbum})
	}
	output.tralbums = tralbumList{list: list.New(tralbumListItems, list.NewDefaultDelegate(), 0, 0)}
	tralbumListComponent := con.ComponentFromModel(
		output.tralbums,
	)

	imageBytes, _ := core.GetBytesFromURL(input.ArtURL)

	tralbumArtModel := con.ComponentFromModel(
		iv.NewImageViewModelFromBytes(imageBytes),
	).SetShrinkToContent(true)
	output.container = lc.NewLinearContainerFromComponents(
		[]*con.Component{
			tralbumListComponent,
			tralbumArtModel.
				SetFocusable(false).
				SetBorderStyle(con.NO_BORDER_STYLE),
		},
	).SetDirection(lc.HORIZONTAL)
	output.band = input
	return
}

/*
Returns the actions associated with the BandModel
*/
func (m BandModel) GetActions() []con.Action {
	output := m.container.GetActions()
	return append(output, con.NewDefaultAction(
		"show-player",
		"Show the audio player",
		"ctrl+p",
		nil,
		func(c *con.Component) {
			client, err := playCmd.GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			playerModel, err := playCmd.NewRPCPlayerComponent(client)
			if err != nil {
				panic(err)
			}
			navshell.GetNavShell().Navstack.Push(navstack.NavigationItem{
				Title: "Now playing",
				Model: playerModel,
			})
		},
		nil,
	))
}

func (m BandModel) Init() tea.Cmd {
	return m.container.Init()
}

func (m BandModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selectedListItem := m.tralbums.list.SelectedItem()
			selectedTralbum, _ := selectedListItem.(tralbumItem)
			targetURL, err := url.Parse(m.band.URL)
			if err != nil {
				panic(fmt.Errorf("error parsing band url '%s': %e", m.band.URL, err))
			}
			fmt.Fprintf(os.Stderr, "targetURL: %+v\n", targetURL)
			targetURL.Path = path.Join(targetURL.Path, selectedTralbum.URL)
			fmt.Fprintf(os.Stderr, "joining targetURL.Path '%s' with selectedTralbum.URL '%s', for %s\n", targetURL.Path, selectedTralbum.URL, targetURL.String())
			tralbumInfo, err := album.GetTralbumFromURL(targetURL.String())
			if err != nil {
				panic(fmt.Errorf("error getting tralbum info from url '%s': %e", targetURL.String(), err))
			}
			navshell.GetNavShell().Navstack.Push(navstack.NavigationItem{
				Title: selectedTralbum.Title(),
				Model: albumTUI.NewTralbumModel(tralbumInfo),
			})
		}
	}

	newTracksModel, cmd := m.tralbums.Update(msg)
	m.tralbums = newTracksModel.(tralbumList)
	cmds = append(cmds, cmd)
	newContainerModel, cmd := m.container.Update(msg)
	(*m.container) = newContainerModel.(lc.LinearContainerModel)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m BandModel) View() string {
	return m.container.View()
}
