package tags

import (
	tagTypes "bandcandy/bandcandy/cmd/search/tags/types"
	"encoding/json"
	"fmt"
	"io"
	"log"

	"github.com/imroc/req/v3"
	"github.com/spf13/cobra"
)

const (
	TAG_SEARCH_API_URL = "https://bandcamp.com/api/bcsearch_public_api/1/tag_search"
)

/*
Returns a new req.Request object (with the necessary body and headers)
using the given client searching with the given search term
*/
func newRequestFromSearchTerm(client *req.Client, term string) *req.Request {
	request := client.R()

	request.SetBodyJsonMarshal(
		struct {
			Prefix string `json:"prefix"`
		}{
			Prefix: term,
		},
	)
	request.SetHeader("accept", "*/*")
	request.SetHeader("accept-language", "en-US,en;q=0.8")
	request.SetHeader("content-type", "application/json; charset=UTF-8")
	request.SetHeader("origin", "https://bandcamp.com")
	request.SetHeader("priority", "u=1, i")
	request.SetHeader("sec-ch-ua", "\"Not:A-Brand\";v=\"99\", \"Brave\";v=\"145\", \"Chromium\";v=\"145\"")
	request.SetHeader("sec-ch-ua-mobile", "?0")
	request.SetHeader("sec-ch-ua-platform", "\"Linux\"")
	request.SetHeader("sec-fetch-dest", "empty")
	request.SetHeader("sec-fetch-mode", "cors")
	request.SetHeader("sec-fetch-site", "same-origin")
	request.SetHeader("sec-gpc", "1")
	request.SetHeader("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")
	request.SetHeader("Cookie", "cookie_preferences={\"allow\":[]}")
	return request
}

/*
Makes the web request and interprets the response from the
tag search API using the given search term
*/
func getTagsFromSearchTerm(term string) (output tagTypes.Response, err error) {
	// Make the request to the API
	client := req.C()
	client.ImpersonateChrome()
	resp, err := newRequestFromSearchTerm(client, term).Post(TAG_SEARCH_API_URL)
	if err != nil {
		return output, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return output, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String())
	}
	// Interpret response as tagTypes.Response
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return output, fmt.Errorf("error reading response body %e", err)
	}
	err = json.Unmarshal(bodyBytes, &output)
	if err != nil {
		return output, fmt.Errorf("error unmarshalling response to bytes %e", err)
	}
	return output, nil
}

func InitTagsCommand() *cobra.Command {
	tagsCmd := &cobra.Command{
		Use:     "tags",
		Short:   "Search for an tag",
		Aliases: []string{"tag"},
		Args:    cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			searchTerm := args[0]
			results, err := getTagsFromSearchTerm(searchTerm)
			if err != nil {
				log.Fatalf("error getting tags from search term: %e", err)
			}

			outputBytes, err := json.MarshalIndent(results, "", "    ")
			if err != nil {
				log.Fatalf("error marshalling results JSON to bytes: %e", err)
			}
			fmt.Println(string(outputBytes))
		},
	}

	return tagsCmd
}
