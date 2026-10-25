package tui

import (
	searchTypes "bandcandy/bandcandy/cmd/search/types"
	"fmt"
	"os"

	cl "github.com/argotnaut/vanitea/componentlist"
	con "github.com/argotnaut/vanitea/container"
	tea "github.com/charmbracelet/bubbletea"
)

/*
The tea.Model for the search page TUI
*/
type SearchModel struct {
	componentList cl.ComponentList
}

/*
Returns a SearchModel initialized from the given TralbumInfo
*/
func NewSearchModel(results []searchTypes.Result) (output SearchModel) {
	var components []*con.Component
	for _, result := range results {
		components = append(
			components,
			con.ComponentFromModel(
				NewResultModel(result),
			).
				SetTitle(result.Heading).
				SetShowTitle(true).
				SetMaximumHeight(10),
		)
	}
	output.componentList = *cl.NewComponentList(components)
	return
}

func (m SearchModel) Init() tea.Cmd {
	return m.componentList.Init()
}

func (m SearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// switch msg := msg.(type) {
	// case tea.KeyMsg:
	// 	switch msg.String() {
	// 	case "enter":
	// 		selectedListItem := m.tralbums.list.SelectedItem()
	// 		selectedTralbum, _ := selectedListItem.(tralbumItem)
	// 		targetURL, err := url.Parse(m.band.URL)
	// 		if err != nil {
	// 			panic(fmt.Errorf("error parsing band url '%s': %e", m.band.URL, err))
	// 		}
	// 		targetURL.Path = path.Join(selectedTralbum.URL)
	// 		tralbumInfo, err := album.GetTralbumFromURL(fmt.Sprintf("%s", targetURL.String()))
	// 		if err != nil {
	// 			panic(fmt.Errorf("error getting tralbum info from url '%s': %e", targetURL.String(), err))
	// 		}
	// 		navshell.GetNavShell().Navstack.Push(navstack.NavigationItem{
	// 			Title: selectedTralbum.Title(),
	// 			Model: albumTUI.NewTralbumModel(tralbumInfo),
	// 		})
	// 	}
	// }

	// newTracksModel, cmd := m.tralbums.Update(msg)
	// m.tralbums = newTracksModel.(tralbumList)
	// cmds = append(cmds, cmd)
	// newContainerModel, cmd := m.container.Update(msg)
	// (*m.container) = newContainerModel.(lc.LinearContainerModel)
	// cmds = append(cmds, cmd)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		fmt.Fprintf(os.Stderr, "search.go: Update(): msg size: %+v\n", msg)
	}

	newComponentList, cmd := m.componentList.Update(msg)
	m.componentList, _ = newComponentList.(cl.ComponentList)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m SearchModel) View() string {
	return m.componentList.View()
}
