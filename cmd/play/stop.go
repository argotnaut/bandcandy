package play

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func InitStopCommand() *cobra.Command {
	stopCmd := &cobra.Command{
		Use:     "stop",
		Short:   "Seek the audio player to the end",
		Aliases: []string{"end"},
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()

			var totalDuration GetTotalReply
			err = client.Call("Player.GetTotalTime", &core.Empty{}, &totalDuration)
			if err != nil {
				panic(fmt.Errorf("error calling Player.GetTotalTime: %e", err))
			}

			seekArgs := SeekArgs{
				SeekToTime: time.Duration(totalDuration),
			}
			err = client.Call("Player.Seek", &seekArgs, &core.Empty{})
			if err != nil {
				panic(fmt.Errorf("error calling Player.Seek: %e", err))
			}
		},
	}

	return stopCmd
}
