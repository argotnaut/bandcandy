package search

import (
	"github.com/spf13/cobra"
)

func InitAlbumsCommand() *cobra.Command {
	albumsCmd := &cobra.Command{
		Use:     "albums",
		Short:   "Search for an album",
		Aliases: []string{"album"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	return albumsCmd
}
