package search

import (
	"bandcandy/bandcandy/cmd/search/types"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"bandcandy/bandcandy/cmd/search/tags"

	"github.com/spf13/cobra"
)

const (
	OBJECT_TYPE_FLAG_NAME = "type"
)

/*
Used for handling completions on the --type flag
*/
type objectTypeMapping struct {
	Names []string
	Value types.ObjectType
}
type objectTypeMappings []objectTypeMapping

/*
Returns the strings that can be used to refer to each objectType
from a list of objectType mappings
*/
func (m objectTypeMappings) getObjectNames() (output []string) {
	for _, mapping := range m {
		output = append(output, mapping.Names...)
	}
	return
}

/*
The list of strings accepted by the --type flag
*/
var objectTypeStringMappings = objectTypeMappings{
	{Names: []string{"band", "artist", "b"}, Value: types.TYPE_BAND},
	{Names: []string{"album", "a"}, Value: types.TYPE_ALBUM},
	{Names: []string{"track", "song", "t"}, Value: types.TYPE_TRACK},
}

/*
Given a string, returns the corresponding types.ObjectType, if any
*/
func mapStringToObjectType(input string) types.ObjectType {
	for _, mapping := range objectTypeStringMappings {
		if slices.Contains(mapping.Names, input) {
			return mapping.Value
		}
	}
	return ""
}

func InitSearchCommand() *cobra.Command {
	var objectType string
	var pageCount int
	var getAllPages bool
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search for bands, albums, and tracks",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			pager := types.NewPagerFromSearchTerm(args[0])
			pager.Type = mapStringToObjectType(objectType)

			var results []types.Result
			var err error
			addNextPageToResults := func() {
				err = pager.GetNextPage()
				if err != nil {
					log.Fatalf("error getting next page: %e", err)
				}
				results = append(results, pager.Results...)
			}
			addNextPageToResults() // Get initial page of results
			if getAllPages {
				pageCount = pager.GetPageCount()
			}
			for i := 2; i <= pageCount; i++ {
				fmt.Printf("Requesting page %d\r", i)
				err = pager.GetNextPage()
				if err != nil {
					log.Fatalf("error getting next page: %e", err)
				}
				results = append(results, pager.Results...)
			}

			outputObject := struct {
				PageCount int
				Results   []types.Result
			}{
				PageCount: pager.GetPageCount(),
				Results:   pager.Results,
			}
			output, err := json.MarshalIndent(outputObject, "", "    ")
			if err != nil {
				panic(err)
			}
			fmt.Printf("\r\n\033[1A\033[K%s\n", string(output))
		},
	}

	searchCmd.Flags().IntVarP(&pageCount, "page-count", "c", 1, "The number of pages of results to request")
	// The "--all" flag should be used with caution, as Bandcamp will block requests if too many are made
	searchCmd.Flags().BoolVarP(&getAllPages, "all", "a", false, "Requests all pages in the results")
	searchCmd.Flags().MarkHidden("all")
	searchCmd.Flags().StringVarP(&objectType, OBJECT_TYPE_FLAG_NAME, "t", "", "The type of object to search for (default all)")
	searchCmd.RegisterFlagCompletionFunc(OBJECT_TYPE_FLAG_NAME,
		func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
			completions := []string{}
			for _, name := range objectTypeStringMappings.getObjectNames() {
				if strings.Contains(name, toComplete) {
					completions = append(completions, name)
				}
			}
			return completions, cobra.ShellCompDirectiveDefault
		},
	)
  searchCmd.AddCommand(tags.InitTagsCommand())

	return searchCmd
}
