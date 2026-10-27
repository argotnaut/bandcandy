package tui

import (
	albumTypes "bandcandy/bandcandy/cmd/album/types"
	playCmd "bandcandy/bandcandy/cmd/play"
	"fmt"
	"io"

	con "github.com/argotnaut/vanitea/container"
	iv "github.com/argotnaut/vanitea/imageview"
	lc "github.com/argotnaut/vanitea/linearcontainer"
	"github.com/argotnaut/vanitea/navshell"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/imroc/req/v3"
	"github.com/kevm/bubbleo/navstack"
)

/*
The tea.Model for the tralbum page TUI
*/
type TralbumModel struct {
	tracks    trackList                // the list.Model for the list of tracks
	container *lc.LinearContainerModel // the container for the tracklist and the album art components
	tralbum   albumTypes.TralbumInfo   // the album tracklist and metadata
}

/*
Returns a byte array representing the image at the given URL
*/
func getImageBytesFromURL(url string) ([]byte, error) {
	client := req.C()
	client.ImpersonateFirefox()
	request := client.R()
	request.SetURL(url)

	resp, err := request.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}
	resBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %e", err)
	}
	return resBytes, nil
}

/*
Returns a TralbumModel initialized from the given TralbumInfo
*/
func NewTralbumModel(input albumTypes.TralbumInfo) (output TralbumModel) {
	var trackListItems []list.Item
	for _, track := range input.Trackinfo {
		trackListItems = append(trackListItems, trackItem(track))
	}
	output.tracks = trackList{list: list.New(trackListItems, list.NewDefaultDelegate(), 0, 0)}
	trackListComponent := con.ComponentFromModel(
		output.tracks,
	)

	imageBytes, _ := getImageBytesFromURL(input.ArtURL)

	tralbumArtModel := con.ComponentFromModel(
		iv.NewImageViewModelFromBytes(imageBytes),
	).SetShrinkToContent(true)
	output.container = lc.NewLinearContainerFromComponents(
		[]*con.Component{
			trackListComponent,
			tralbumArtModel.
				SetFocusable(false).
				SetBorderStyle(con.NO_BORDER_STYLE),
		},
	).SetDirection(lc.HORIZONTAL)
	output.tralbum = input
	return
}

/*
Returns the actions associated with the TralbumModel
*/
func (m TralbumModel) GetActions() []con.Action {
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

func (m TralbumModel) Init() tea.Cmd {
	return m.container.Init()
}

func (m TralbumModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selectedListItem := m.tracks.list.SelectedItem()
			selectedTrack, _ := selectedListItem.(trackItem)
			url, err := albumTypes.TrackInfo(selectedTrack).GetFileLink()
			if err != nil {
				panic(err)
			}
			client, err := playCmd.PlayTrackAtURL(url)
			if err != nil {
				panic(fmt.Errorf("error playing track at URL '%s': %e", url, err))
			}
			playerModel, err := playCmd.NewRPCPlayerComponent(client)
			if err != nil {
				panic(err)
			}
			navshell.GetNavShell().Navstack.Push(navstack.NavigationItem{
				Title: selectedTrack.Title(),
				Model: playerModel,
			})
		}
	}

	newTracksModel, cmd := m.tracks.Update(msg)
	m.tracks = newTracksModel.(trackList)
	cmds = append(cmds, cmd)
	newContainerModel, cmd := m.container.Update(msg)
	(*m.container) = newContainerModel.(lc.LinearContainerModel)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m TralbumModel) View() string {
	return m.container.View()
}
