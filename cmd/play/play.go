package play

import (
	"bandcandy/bandcandy/core"
	coreTypes "bandcandy/bandcandy/core/types"
	"fmt"
	"io"
	"net/rpc"

	tea "github.com/charmbracelet/bubbletea"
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

func PlayTrackAtURL(url string) (client *rpc.Client, err error) {
	resp, err := getAudioFromURL(url)
	if err != nil {
		return client, fmt.Errorf("error getting audio from url '%s': %e", url, err)
	}
	respBytes, err := io.ReadAll(resp)
	if err != nil {
		return client, fmt.Errorf("error reading bytes from response: %e", err)
	}
	client, err = GetPlayerConnection()
	if err != nil {
		return nil, fmt.Errorf("error connecting to player: %e", err)
	}
	setAudioArgs := SetAudioArgs{
		AudioFileType: MP3_FILE_TYPE,
		File:          respBytes,
	}
	err = client.Call("Player.SetAudio", &setAudioArgs, &core.Empty{})
	if err != nil {
		return client, fmt.Errorf("error calling Player.SetAudio: %e", err)
	}
	return
}

func InitPlayCommand() *cobra.Command {
	playCmd := &cobra.Command{
		Use:   "play",
		Short: "Play audio from a link",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			client, err := PlayTrackAtURL(args[0])
			if err != nil {
				panic(fmt.Errorf("error playing track at URL '%s': %e", args[0], err))
			}
			useTUI, err := cmd.Flags().GetBool(string(coreTypes.TUI))
			if useTUI {
				model, err := NewRPCPlayerComponent(client)
				if err != nil {
					panic(err)
				}
				tea.NewProgram(model, tea.WithAltScreen()).Run()
			}
		},
	}

	return playCmd
}
