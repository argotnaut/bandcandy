package discover

import (
	discoTypes "bandcandy/bandcandy/cmd/discover/types"
	"bandcandy/bandcandy/core/types"
	"encoding/json"
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

func InitDiscoverCommand() *cobra.Command {
	discoverCmd := &cobra.Command{
		Use:     "discover",
		Short:   "Manage tags",
		Aliases: []string{"discovery", "disco", "disc"},
		Run: func(cmd *cobra.Command, args []string) {
			var tags []types.Tag
			for _, arg := range args {
				tags = append(tags, types.Tag{Slug: arg})
			}
			pager := discoTypes.NewPagerFromTags(tags)

			var err error
			var results []discoTypes.Result
			for i := 0; i < 3; i++ {
				err = pager.GetNextPage()
				if err != nil {
					log.Fatalf("error getting next page: %e", err)
				}
				results = append(results, pager.Results...)
			}

			output, err := json.MarshalIndent(results, "", "    ")
			if err != nil {
				log.Fatalln(err)
			}
			fmt.Println(string(output))

		},
	}

	return discoverCmd
}
