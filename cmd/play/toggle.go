package play

import (
	"bandcandy/bandcandy/core"
	"fmt"

	"github.com/spf13/cobra"
)

func InitTogglePlayStateCommand() *cobra.Command {
	togglePlayStateCmd := &cobra.Command{
		Use:   "toggle",
		Short: "toggle the play state of the audio player",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()

			err = client.Call("Player.PlayPause", &core.Empty{}, &core.Empty{})
			if err != nil {
				fmt.Println("Error calling MockPlayer.SetSongName:", err)
				return
			}
		},
	}

	return togglePlayStateCmd
}
