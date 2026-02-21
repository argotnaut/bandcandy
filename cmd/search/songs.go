package search

import (
	"github.com/spf13/cobra"
)

func InitSongsCommand() *cobra.Command {
	songsCmd := &cobra.Command{
		Use:     "songs",
		Short:   "Search for an song",
		Aliases: []string{"song"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	return songsCmd
}
