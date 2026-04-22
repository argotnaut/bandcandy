package band

import (
	"bandcandy/bandcandy/cmd/album"
	bandTUI "bandcandy/bandcandy/cmd/band/tui"
	bandTypes "bandcandy/bandcandy/cmd/band/types"
	coreTypes "bandcandy/bandcandy/core/types"

	af "github.com/argotnaut/vanitea/appframe"
	con "github.com/argotnaut/vanitea/container"
	tea "github.com/charmbracelet/bubbletea"

	"bandcandy/bandcandy/core"
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

func getBandInfoFromURL(url string) (output bandTypes.BandInfo, err error) {
	resp, err := core.GetBytesFromURL(url)
	if err != nil {
		panic(err)
	}
	// Parse web response into HTML
	root, err := html.Parse(bytes.NewReader(resp))
	if root == nil {
		err = fmt.Errorf("parsed search page response HTML structure was nil")
	}
	if err != nil {
		return output, fmt.Errorf("error parsing search page response HTML structure: %e", err)
	}

	output, err = bandTypes.BandInfoFromHTML(root)
	if err != nil {
		if errAsMusicGridNotFoundErr, ok := err.(bandTypes.MusicGridNotFoundError); ok {
			return output, errAsMusicGridNotFoundErr
		}
		return output, fmt.Errorf("error getting band info from html: %e", err)
	}
	output.URL = url
	return
}

func InitBandCommand() *cobra.Command {
	bandCmd := &cobra.Command{
		Use:     "band",
		Short:   "Read band page",
		Aliases: []string{"artist"},
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			bandInfo, err := getBandInfoFromURL(args[0])
			useTUI, err := cmd.Flags().GetBool(string(coreTypes.TUI))
			if useTUI {
				tea.NewProgram(
					af.NewAppFrame(
						bandInfo.Title,
						[]*con.Component{
							con.ComponentFromModel(
								bandTUI.NewBandModel(bandInfo),
							).SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
						},
					),
					tea.WithAltScreen(),
				).Run()
			} else {
				if err != nil {
					if _, ok := err.(bandTypes.MusicGridNotFoundError); ok {
						// Handles when some artists' Bandcamp pages redirect to one of their albums' pages
						albumCommand := album.InitAlbumCommand()
						albumCommand.Run(albumCommand, args)
						return
					} else {
						panic(err)
					}
				}
				output, err := json.MarshalIndent(bandInfo, "", "    ")
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s\n", string(output))
			}

		},
	}

	return bandCmd
}
