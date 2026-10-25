package search

import (
	"bandcandy/bandcandy/cmd/search/tags"
	"bandcandy/bandcandy/cmd/search/tui"
	"bandcandy/bandcandy/cmd/search/types"
	coreTypes "bandcandy/bandcandy/core/types"

	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"

	af "github.com/argotnaut/vanitea/appframe"
	con "github.com/argotnaut/vanitea/container"
	tea "github.com/charmbracelet/bubbletea"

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
			searchTerm := args[0]
			pager := types.NewPagerFromSearchTerm(searchTerm)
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
			pagerResults, err := pager.GetPagesWithProgress(2, pageCount)
			if err != nil {
				panic(fmt.Errorf("error getting results pages: %e", err))
			}
			results = append(results, pagerResults...)

			useTUI, err := cmd.Flags().GetBool(string(coreTypes.TUI))
			if useTUI {
				tea.NewProgram(
					af.NewAppFrame(
						fmt.Sprintf("Search: %s", searchTerm),
						[]*con.Component{
							con.ComponentFromModel(
								tui.NewSearchModel(results),
							).SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
						},
					),
					tea.WithAltScreen(),
				).Run()
			} else {
				outputObject := struct {
					PageCount int
					Results   []types.Result
				}{
					PageCount: pager.GetPageCount(),
					Results:   results,
				}
				output, err := json.MarshalIndent(outputObject, "", "    ")
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s\n", string(output))
			}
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
