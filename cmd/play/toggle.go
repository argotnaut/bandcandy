package play

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"net"
	"net/rpc"
	"os/exec"

	"github.com/spf13/cobra"
)

const CONNECTION_RETRIES = 3 // TODO: make this part of an audio player 'singleton'

func InitTogglePlayStateCommand() *cobra.Command {
	togglePlayStateCmd := &cobra.Command{
		Use:   "toggle",
		Short: "toggle the play state of the audio player",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := rpc.Dial("tcp", fmt.Sprintf("%s:%d", PLAYER_SERVER_HOST, PLAYER_SERVER_PORT))
			for i := 0; i < CONNECTION_RETRIES; i++ {
				if err == nil {
					break
				}
				if _, isOpErr := err.(*net.OpError); !isOpErr {
					break
				}
				fmt.Println("Starting audio player server")
				serverCmd := exec.Command(core.APP, InitStartPlayerCommand().Use)
				err = serverCmd.Start()
				if err != nil {
					panic(err)
				}
				client, err = rpc.Dial("tcp", fmt.Sprintf("%s:%d", PLAYER_SERVER_HOST, PLAYER_SERVER_PORT))
			}
			if err != nil {
				panic(err)
			}
			defer client.Close()

			newSongName := "my-new-song"
			var result SetSongNameReply

			err = client.Call("MockPlayer.SetSongName", newSongName, &result)
			if err != nil {
				fmt.Println("Error calling MockPlayer.SetSongName:", err)
				return
			}

			fmt.Println("Result of MockPlayer.SetSongName:", result)
		},
	}

	return togglePlayStateCmd
}
