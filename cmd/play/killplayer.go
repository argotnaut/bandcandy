package play

import (
	"bandcandy/bandcandy/core"

	"github.com/spf13/cobra"
)

func InitKillPlayerCommand() *cobra.Command {
	killPlayerCmd := &cobra.Command{
		Use:   "kill-player",
		Short: "Kill the audio player server process",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()
			client.Call("AudioPlayerServer.Quit", &core.Empty{}, &core.Empty{})
		},
	}

	return killPlayerCmd
}
