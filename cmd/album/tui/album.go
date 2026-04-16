package tui

import (
	albumTypes "bandcandy/bandcandy/cmd/album/types"
	"fmt"
	"io"
	"time"

	con "github.com/argotnaut/vanitea/container"
	iv "github.com/argotnaut/vanitea/imageview"
	lc "github.com/argotnaut/vanitea/linearcontainer"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/imroc/req/v3"
)

type TralbumModel struct {
	trackList  *con.Component
	tralbumArt *con.Component
	container  *lc.LinearContainerModel
	tralbum    albumTypes.TralbumInfo
}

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

func NewTralbumModel(input albumTypes.TralbumInfo) (output TralbumModel) {
	var trackListItems []list.Item
	for i, track := range input.Trackinfo {
		timeFormat := "04:05"
		if track.Duration.Hours() > 1 {
			timeFormat = "15:04:05"
		}
		trackListItems = append(trackListItems, trackItem{
			title: fmt.Sprintf("%d - %s", i, track.Title),
			desc:  time.Unix(0, 0).UTC().Add(track.Duration).Format(timeFormat),
		})
	}
	trackListModel := con.ComponentFromModel(
		trackList{list: list.New(trackListItems, list.NewDefaultDelegate(), 0, 0)},
	)
	output.trackList = trackListModel

	imageBytes, _ := getImageBytesFromURL(input.ArtURL)

	output.tralbumArt = con.ComponentFromModel(
		iv.NewImageViewModelFromBytes(imageBytes),
	).SetShrinkToContent(true)
	output.container = lc.NewLinearContainerFromComponents(
		[]*con.Component{
			output.trackList.SetBorderStyle(con.NO_BORDER_STYLE),
			output.tralbumArt.SetFocusable(false),
		},
	).SetDirection(lc.HORIZONTAL)
	output.tralbum = input
	return
}

func (m TralbumModel) Init() tea.Cmd {
	return m.container.Init()
}

func (m TralbumModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	newContainerModel, cmd := m.container.Update(msg)
	(*m.container) = newContainerModel.(lc.LinearContainerModel)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m TralbumModel) View() string {
	return m.container.View()
}
