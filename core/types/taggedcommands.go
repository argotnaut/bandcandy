package types

import "github.com/spf13/cobra"

type CommandTag string

const (
	TUI CommandTag = "tui"
)

type TaggedCommand struct {
	Command *cobra.Command
	Tags    []CommandTag
}

type TaggedCommands []TaggedCommand

func (commands *TaggedCommands) ApplyCommonFlags() *TaggedCommands {
	if commands == nil {
		return nil
	}
	for _, taggedCommand := range *commands {
		for _, tag := range taggedCommand.Tags {
			switch tag {
			case TUI:
				taggedCommand.Command.Flags().Bool(
					string(TUI),
					false,
					"Show a TUI interface instead of printing to stdout",
				)
			}
		}
	}
	return commands
}

func (commands TaggedCommands) AddCommands(rootCmd *cobra.Command) (output *cobra.Command) {
	for _, subCommand := range commands {
		rootCmd.AddCommand(subCommand.Command)
	}
	return rootCmd
}
