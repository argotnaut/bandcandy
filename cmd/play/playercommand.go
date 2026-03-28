package play

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

func InitPlayerCommand() *cobra.Command {
	playerCmd := &cobra.Command{
		Use:   "player",
		Short: "view and manage the state of the audio player",
		Run: func(cmd *cobra.Command, args []string) {
			client, err := GetPlayerConnection()
			if err != nil {
				panic(err)
			}
			defer client.Close()

			model, err := NewRPCPlayerComponent(client)
			if err != nil {
				panic(err)
			}
			tea.NewProgram(model, tea.WithAltScreen()).Run()
		},
	}

	playerCmd.AddCommand(InitPlayCommand())
	playerCmd.AddCommand(InitStartPlayerCommand())
	playerCmd.AddCommand(InitTogglePlayStateCommand())
	playerCmd.AddCommand(InitForwardCommand())
	playerCmd.AddCommand(InitBackwardCommand())
	playerCmd.AddCommand(InitStopCommand())
	playerCmd.AddCommand(InitRewindCommand())
	playerCmd.AddCommand(InitKillPlayerCommand())
	return playerCmd
}
