package search

import (
	"bandcandy/bandcandy/cmd/search/tags"

	"github.com/spf13/cobra"
)

func InitSearchCommand() *cobra.Command {
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search for objects",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	searchCmd.AddCommand(tags.InitTagsCommand())

	return searchCmd
}
