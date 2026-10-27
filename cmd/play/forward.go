package play

import (
	"bandcandy/bandcandy/core"
	coreTypes "bandcandy/bandcandy/core/types"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

const (
	DEFAULT_FORWARD_INTERVAL_SEC = 30 // The number of seconds by which to change the audio player position
)

func InitForwardCommand() *cobra.Command {
	var forwardInterval int
	forwardCmd := &cobra.Command{
		Use:   "forward",
		Short: "Seek the audio player forward by a given number of seconds",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()

			var currentTime GetCurrentReply
			err = client.Call("Player.GetCurrentTime", &core.Empty{}, &currentTime)
			if err != nil {
				panic(fmt.Errorf("error calling Player.GetCurrentTime: %e", err))
			}

			seekArgs := SeekArgs{
				SeekToTime: time.Duration(currentTime) + (time.Second * time.Duration(forwardInterval)),
			}
			err = client.Call("Player.Seek", &seekArgs, &core.Empty{})
			if err != nil {
				panic(fmt.Errorf("error calling Player.Seek: %e", err))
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

	forwardCmd.Flags().IntVarP(&forwardInterval, "interval", "i", DEFAULT_FORWARD_INTERVAL_SEC, "The number of seconds by which to advance the player position")

	return forwardCmd
}
