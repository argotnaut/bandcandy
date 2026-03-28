package play

import (
	"bandcandy/bandcandy/core"
	"fmt"

	"github.com/spf13/cobra"
)

func InitRewindCommand() *cobra.Command {
	rewindCmd := &cobra.Command{
		Use:   "rewind",
		Short: "Seek the audio player to the beginning",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()
			seekArgs := SeekArgs{
				SeekToTime: 0,
			}
			err = client.Call("Player.Seek", &seekArgs, &core.Empty{})
			if err != nil {
				panic(fmt.Errorf("error calling Player.Seek: %e", err))
			}
		},
	}

	return rewindCmd
}
