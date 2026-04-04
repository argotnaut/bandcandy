package play

import (
	"bandcandy/bandcandy/core/types"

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

	taggedCommands := types.TaggedCommands{
		{
			Command: InitPlayCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitStartPlayerCommand(),
		},
		{
			Command: InitTogglePlayStateCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitForwardCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitBackwardCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitStopCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitRewindCommand(),
			Tags:    []types.CommandTag{types.TUI},
		},
		{
			Command: InitKillPlayerCommand(),
		},
	}
	taggedCommands.ApplyCommonFlags()
	return taggedCommands.AddCommands(playerCmd)
}
