package search

import (
	"bandcandy/bandcandy/cmd/search/types"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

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
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search for objects",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			pager := types.NewPagerFromSearchTerm(args[0])
			pager.Type = mapStringToObjectType(objectType)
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

	searchCmd.Flags().StringVarP(&objectType, OBJECT_TYPE_FLAG_NAME, "t", "", "The type of object to search for")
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

	return searchCmd
}
