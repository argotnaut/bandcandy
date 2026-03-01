package tags

import (
	"bandcandy/bandcandy/core/types"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"slices"

	"github.com/imroc/req/v3"
	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

const (
	DISCOVER_PAGE_URL         = "https://bandcamp.com/discover/"
	DATA_BLOB_ATTR_NAME       = "data-blob"
	DISCOVERY_METADATA_DIV_ID = "DiscoverApp"
)

/*
A struct representing the data structure in the discovery page which lists available tags
*/
type DataBlob struct {
	AppData struct {
		InitialState struct {
			Categories []types.Tag `json:"categories"`
			Genres     []types.Tag `json:"genres"`
			Subgenres  []types.Tag `json:"subgenres"`
			CustomTags []types.Tag `json:"customTags"`
			Slices     []types.Tag `json:"slices"`
			Locations  []types.Tag `json:"locations"`
			Times      []types.Tag `json:"times"`
		} `json:"initialState"`
	} `json:"appData"`
}

/*
Makes the web request to the discover page and returns the response bytes
*/
func getDiscoverPage() (io.Reader, error) {
	client := req.C()
	client.ImpersonateChrome()
	resp, err := client.R().Get(DISCOVER_PAGE_URL)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}

	return resp.Body, nil
}

/*
Parses the HTML of the discover page response and returns the string of the tag list object
*/
func getDataBlobFromHTML(doc *html.Node) (dataBlob string, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		// look for the "data-blob" attribute on that element
		idAttrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
			return a.Key == "id"
		})
		// look for an element with the correct id
		if idAttrIdx > -1 && node.Attr[idAttrIdx].Val == DISCOVERY_METADATA_DIV_ID {
			dataBlobAttrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
				return a.Key == DATA_BLOB_ATTR_NAME
			})
			if dataBlobAttrIdx > -1 {
				dataBlob = node.Attr[dataBlobAttrIdx].Val
				return // base case
			}
		}

		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)

	if dataBlob == "" {
		return dataBlob, fmt.Errorf("no elements with data-blob attribute found in HTML")
	}
	return
}

/*
Makes the web request to the discovery page and parses the response into a list of tags
*/
func getTagsFromDiscoverPage() ([]types.Tag, error) {
	resp, err := getDiscoverPage()
	if err != nil {
		return nil, err
	}

	root, err := html.Parse(resp)
	if root == nil {
		err = fmt.Errorf("parsed HTML structure was nil")
	}
	if err != nil {
		return nil, fmt.Errorf("error parsing discover page HTML structure: %e", err)
	}

	data, err := getDataBlobFromHTML(root)
	if err != nil {
		return nil, fmt.Errorf("error getting tag data from discovery page: %e", err)
	}

	var dataBlob DataBlob
	err = json.Unmarshal([]byte(data), &dataBlob)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling tag data: %e", err)
	}

	var tags []types.Tag
	// These are expected to potentially be parent genres and not child genres
	genres := dataBlob.AppData.InitialState.Genres
	// These will be neither parent nor child tags. Their slugs are their IDs in string form
	locations := dataBlob.AppData.InitialState.Locations
	// These are expected to potentially be child genres and not parent genres
	subgenres := dataBlob.AppData.InitialState.Subgenres

	// Hook up all the tags' parent/child pointers
	tags = append(tags, locations...)
	for g := range genres { // iterate over potential parent genres
		for s := range subgenres { // iterate over potential child genres
			if subgenres[s].ParentSlug == genres[g].Slug {
				// get the parent and child to point to each other
				subgenres[s].Parent = &genres[g]
				genres[g].Children = append(genres[g].Children, &subgenres[s])
			}
		}
	}
	tags = append(tags, genres...)
	tags = append(tags, subgenres...)

	return tags, nil
}

func InitListCommand() *cobra.Command {
	listCmd := &cobra.Command{
		Use:     "list",
		Short:   "List tags",
		Aliases: []string{"ls"},
		Run: func(cmd *cobra.Command, args []string) {
			tags, err := getTagsFromDiscoverPage()
			outputBytes, err := json.MarshalIndent(tags, "", "    ")
			if err != nil {
				log.Fatalf("error marshalling tags slice to bytes %e", err)
			}

			fmt.Println(string(outputBytes))
		},
	}

	return listCmd
}
