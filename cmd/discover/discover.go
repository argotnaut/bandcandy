package discover

import (
	discoTypes "bandcandy/bandcandy/cmd/discover/types"
	"bandcandy/bandcandy/core/types"
	"encoding/json"
	"fmt"
	"log"
	"math"

	"github.com/spf13/cobra"
)

func InitDiscoverCommand() *cobra.Command {
	var batchResultSize int
	var pageCount int
	var getAllPages bool
	discoverCmd := &cobra.Command{
		Use:     "discover",
		Short:   "Search the discovery page",
		Aliases: []string{"discovery", "disco", "disc"},
		Run: func(cmd *cobra.Command, args []string) {
			var tags []types.Tag
			for _, arg := range args {
				tags = append(tags, types.Tag{Slug: arg})
			}
			pager := discoTypes.NewPagerFromTags(tags)
			pager.BatchResultSize = batchResultSize

			var err error
			var results []discoTypes.Result
			addNextPageToResults := func() {
				err = pager.GetNextPage()
				if err != nil {
					log.Fatalf("error getting next page: %e", err)
				}
				results = append(results, pager.Results...)
			}
			addNextPageToResults() // Get initial page of results
			if getAllPages {
				pageCount = int(
					math.Round(
						float64(pager.TotalResultCount) / float64(batchResultSize),
					),
				)
			}
			for i := 2; i <= pageCount; i++ {
				fmt.Printf("Requesting page %d\r", i)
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
			fmt.Printf("\r\n\033[1A\033[K%s\n", string(output))

		},
	}

	discoverCmd.Flags().IntVarP(&batchResultSize, "page-size", "s", discoTypes.DEFAULT_BATCH_RESULT_SIZE, "The number of results to receive per page")
	discoverCmd.Flags().IntVarP(&pageCount, "page-count", "c", 1, "The number of pages of results to request")
	// The "--all" flag should be used with caution, as Bandcamp will block requests if too many are made
	discoverCmd.Flags().BoolVarP(&getAllPages, "all", "a", false, "Requests all pages in the results")
	discoverCmd.Flags().MarkHidden("all")

	return discoverCmd
}
