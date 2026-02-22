package search

import (
	"bandcandy/bandcandy/cmd/search/tags"

	"github.com/spf13/cobra"
)

func InitSearchCommand() *cobra.Command {
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search for artists, albums, songs, or tags",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	searchCmd.AddCommand(InitArtistsCommand())
	searchCmd.AddCommand(InitAlbumsCommand())
	searchCmd.AddCommand(InitSongsCommand())
	searchCmd.AddCommand(tags.InitTagsCommand())

	return searchCmd
}
