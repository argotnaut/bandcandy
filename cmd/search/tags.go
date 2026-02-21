package search

import (
	"github.com/spf13/cobra"
)

func InitTagsCommand() *cobra.Command {
	tagsCmd := &cobra.Command{
		Use:     "tags",
		Short:   "Search for an tag",
		Aliases: []string{"tag"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	return tagsCmd
}
