package play

import (
	"bandcandy/bandcandy/cmd/play/types"
	"fmt"
	"io"
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/imroc/req/v3"
	"github.com/spf13/cobra"
)

/*
Get the response from the given URL
*/
func getAudioFromURL(url string) (io.Reader, error) {
	client := req.C()
	client.ImpersonateChrome()
	resp, err := client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}

	return resp.Body, nil
}

func InitPlayCommand() *cobra.Command {
	playCmd := &cobra.Command{
		Use:   "play",
		Short: "Play audio from a link",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			url := args[0]
			resp, err := getAudioFromURL(url)
			if err != nil {
				panic(fmt.Errorf("error getting audio from url '%s': %e", url, err))
			}
			respBytes, err := io.ReadAll(resp)
			if err != nil {
				panic(fmt.Errorf("error reading bytes from response: %e", err))
			}
			player, err := types.NewPlayer(audio.NewContext(44100), types.MP3_FILE_TYPE, respBytes)
			if err != nil {
				log.Fatalf("Error creating the audio player: %+v", err)
			}
			model := types.NewPlayerComponent(*player)
			tea.NewProgram(model, tea.WithAltScreen()).Run()
		},
	}

	return playCmd
}
