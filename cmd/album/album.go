package album

import (
	albumTUI "bandcandy/bandcandy/cmd/album/tui"
	albumTypes "bandcandy/bandcandy/cmd/album/types"
	"bandcandy/bandcandy/core"
	coreTypes "bandcandy/bandcandy/core/types"
	"bytes"
	"encoding/json"
	"fmt"

	af "github.com/argotnaut/vanitea/appframe"

	con "github.com/argotnaut/vanitea/container"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

const (
	TRALBUM_INFO_ATTR_NAME   = "data-tralbum" // The name of the HTML tag attribute that holds the track/album info
	TRALBUM_ART_ID           = "tralbumArt"   // The ID of the div containing the album art image
	TRALBUM_ART_ANCHOR_CLASS = "popupImage"   // The class of the 'a' tag which links to the larger album image
)

/*
Parses out the album art URL from the given HTML node
*/
func GetAlbumArtURLFromHTML(root *html.Node) (output string, err error) {
	artDiv, err := core.GetElementWithIDFromHTML(root, TRALBUM_ART_ID)
	if err != nil {
		return output, fmt.Errorf("error finding the album art div: %e", err)
	}
	imageElement, err := core.GetElementWithClassFromHTML(artDiv, TRALBUM_ART_ANCHOR_CLASS)
	if err != nil {
		return output, fmt.Errorf("error finding img tag in album art div: %e", err)
	}
	albumArtURL, err := core.GetValueFromAttribute(imageElement, "href")
	if err != nil {
		return output, fmt.Errorf("error getting image source from album art img element: %e", err)
	}
	return fmt.Sprintf("%s", albumArtURL), nil
}

/*
Returns the track/album data from the bytes of the web response
*/
func GetTralbumFromURL(url string) (output albumTypes.TralbumInfo, err error) {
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
	tralbumElements, err := core.GetElementsWithAttributeFromHTML(root, TRALBUM_INFO_ATTR_NAME)
	if err != nil || len(tralbumElements) < 1 {
		return output, fmt.Errorf("error finding an HTML element that has the '%s' attribute: %e", TRALBUM_INFO_ATTR_NAME, err)
	}
	escapedDataSearchString, err := core.GetValueFromAttribute(tralbumElements[0], TRALBUM_INFO_ATTR_NAME)
	if err != nil {
		return output, fmt.Errorf("error finding attribute name %s in HTML: %e", TRALBUM_INFO_ATTR_NAME, err)
	}
	unescapedDataSearchString := html.UnescapeString(escapedDataSearchString)
	err = json.Unmarshal([]byte(unescapedDataSearchString), &output)
	if err != nil {
		return output, fmt.Errorf("error unmarshalling tralbum info string into struct: %e", err)
	}

	output.ArtURL, err = GetAlbumArtURLFromHTML(root)
	if err != nil {
		return output, fmt.Errorf("error getting album art from tralbum page: %e", err)
	}
	return output, nil
}

func InitAlbumCommand() *cobra.Command {
	albumCmd := &cobra.Command{
		Use:   "album",
		Short: "Read album page",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			tralbumInfo, err := GetTralbumFromURL(args[0])
			if err != nil {
				panic(err)
			}

			useTUI, err := cmd.Flags().GetBool(string(coreTypes.TUI))

			if useTUI {
				tea.NewProgram(
					af.NewAppFrame(
						tralbumInfo.Current.Title,
						[]*con.Component{
							con.ComponentFromModel(
								albumTUI.NewTralbumModel(tralbumInfo),
							).SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
						},
					),
					tea.WithAltScreen(),
				).Run()
			} else {
				band := coreTypes.Band{
					Name: tralbumInfo.Artist,
				}
				album := coreTypes.Album{
					Title:  tralbumInfo.Current.Title,
					Band:   &band,
					ArtURL: tralbumInfo.ArtURL,
				}
				for _, trackinfo := range tralbumInfo.Trackinfo {
					trackFileURL, err := trackinfo.GetFileLink()
					if err != nil {
						panic(err)
					}
					newTrack := coreTypes.Track{
						Title:    trackinfo.Title,
						Duration: trackinfo.Duration,
						Link:     trackFileURL,
						Band:     &band,
						Album:    &album,
					}
					album.Tracks = append(album.Tracks, newTrack)
				}
				output, err := json.MarshalIndent(album, "", "    ")
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s\n", string(output))
			}

		},
	}

	return albumCmd
}
