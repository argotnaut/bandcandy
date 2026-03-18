package album

import (
	albumTypes "bandcandy/bandcandy/cmd/album/types"
	"bandcandy/bandcandy/core"
	coreTypes "bandcandy/bandcandy/core/types"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/imroc/req/v3"
	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

const (
	TRALBUM_INFO_ATTR_NAME = "data-tralbum" // The name of the HTML tag attribute that holds the track/album info
)

/*
Makes the web request to an album page and returns the response
*/
func getAlbumPage(url string) (io.Reader, error) {
	client := req.C()
	client.ImpersonateFirefox()
	request := client.R()
	request.SetURL(url)

	resp, err := request.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}
	return resp.Body, nil
}

/*
Returns the track/album data from the bytes of the web response
*/
func getTralbumFromResponse(resp io.Reader) (output albumTypes.TralbumInfo, err error) {
	respBytes, err := io.ReadAll(resp)
	if err != nil {
		return output, fmt.Errorf("error reading bytes from search page response: %e", err)
	}
	// Parse web response into HTML
	root, err := html.Parse(bytes.NewReader(respBytes))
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

	return output, nil
}

func InitAlbumCommand() *cobra.Command {
	albumCmd := &cobra.Command{
		Use:   "album",
		Short: "Read album page",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			resp, err := getAlbumPage(args[0])
			if err != nil {
				panic(err)
			}
			tralbumInfo, err := getTralbumFromResponse(resp)
			if err != nil {
				panic(err)
			}
			band := coreTypes.Band{
				Name: tralbumInfo.Artist,
			}
			album := coreTypes.Album{
				Title: tralbumInfo.Current.Title,
				Band:  &band,
			}
			for _, trackinfo := range tralbumInfo.Trackinfo {
				trackFileURL, err := trackinfo.GetFileLink()
				if err != nil {
					panic(err)
				}
				newTrack := coreTypes.Track{
					Title:    trackinfo.Title,
					Duration: time.Duration(trackinfo.Duration * float64(time.Second)),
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

		},
	}

	return albumCmd
}
