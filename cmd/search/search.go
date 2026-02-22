package search

import (
	"bandcandy/bandcandy/cmd/search/types"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func InitSearchCommand() *cobra.Command {
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search for objects",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			pager := types.NewPagerFromSearchTerm(args[0])
			err := pager.GetNextPage()
			if err != nil {
				panic(err)
			}

			output, err := json.MarshalIndent(pager.Results, "", "    ")
			if err != nil {
				panic(err)
			}
			fmt.Println(string(output))
		},
	}

	return searchCmd
}
