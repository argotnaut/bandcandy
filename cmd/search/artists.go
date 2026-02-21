package search

import (
	"github.com/spf13/cobra"
)

func InitArtistsCommand() *cobra.Command {
	artistsCmd := &cobra.Command{
		Use:     "artists",
		Short:   "Search for an artist",
		Aliases: []string{"artist"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	return artistsCmd
}
