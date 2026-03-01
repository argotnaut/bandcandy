package tags

import (
	"github.com/spf13/cobra"
)

func InitTagsCommand() *cobra.Command {
	tagsCmd := &cobra.Command{
		Use:     "tags",
		Short:   "Manage tags",
		Aliases: []string{"tag"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	tagsCmd.AddCommand(InitListCommand())

	return tagsCmd
}
