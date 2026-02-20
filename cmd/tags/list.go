package tags

import (
	"bytes"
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

func getTagsFromDiscoverPage() {
	resp, err := getDiscoverPage()
	if err != nil {
		log.Fatalln(err)
	}

	root, err := html.Parse(resp)
	if root == nil {
		err = fmt.Errorf("parsed HTML structure was nil")
	}
	if err != nil {
		log.Fatalf("error parsing discover page HTML structure: %e", err)
	}

	data, err := getDataBlobFromHTML(root)
	if err != nil {
		log.Fatalf("error getting tag data from discovery page: %e", err)
	}

	uglyJSON := []byte(data)
	var prettyJSONBuffer bytes.Buffer
	err = json.Indent(&prettyJSONBuffer, uglyJSON, "", "\t")
	if err != nil {
		log.Fatalf("error printing output as JSON: %e", err)
	}
	fmt.Println(prettyJSONBuffer.String())
}

func InitListCommand() *cobra.Command {
	listCmd := &cobra.Command{
		Use:     "list",
		Short:   "List tags",
		Aliases: []string{"ls"},
		Run: func(cmd *cobra.Command, args []string) {
			getTagsFromDiscoverPage()
		},
	}

	return listCmd
}
