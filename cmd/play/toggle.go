package play

import (
	"bandcandy/bandcandy/core"
	coreTypes "bandcandy/bandcandy/core/types"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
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

	return togglePlayStateCmd
}
