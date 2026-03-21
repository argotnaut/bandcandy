package band

import (
	"bandcandy/bandcandy/cmd/album"
	bandTypes "bandcandy/bandcandy/cmd/band/types"
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/imroc/req/v3"
	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

/*
Makes the web request to an artist page and returns the response
*/
func getBandPage(url string) (io.Reader, error) {
	client := req.C()
	client.ImpersonateFirefox()
	request := client.R()
	request.SetURL(url)

	resp, err := request.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String())
	}
	return resp.Body, nil
}

func getBandInfoFromResponse(resp io.Reader) (output bandTypes.BandInfo, err error) {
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

	output, err = bandTypes.BandInfoFromHTML(root)
	if err != nil {
		if errAsMusicGridNotFoundErr, ok := err.(bandTypes.MusicGridNotFoundError); ok {
			return output, errAsMusicGridNotFoundErr
		}
		return output, fmt.Errorf("error getting band info from html: %e", err)
	}
	return
}

func InitBandCommand() *cobra.Command {
	bandCmd := &cobra.Command{
		Use:     "band",
		Short:   "Read band page",
		Aliases: []string{"artist"},
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			resp, err := getBandPage(args[0])
			if err != nil {
				panic(err)
			}
			bandInfo, err := getBandInfoFromResponse(resp)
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

		},
	}

	return bandCmd
}
