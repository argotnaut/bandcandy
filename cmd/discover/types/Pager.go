package types

import (
	"bandcandy/bandcandy/core/types"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/imroc/req/v3"
)

const (
	DISCOVER_PAGE_API_URL     = "https://bandcamp.com/api/discover/1/discover_web"
	DISCOVER_PAGE_REFERER_URL = "https://bandcamp.com/discover/"
	DISCOVER_METADATA_DIV_ID  = "DiscoverApp"
	DEFAULT_BATCH_RESULT_SIZE = 60
)

/*
Manages paging through the results from the discovery page
*/
type Pager struct {
	// The tags used to search for results
	Tags []types.Tag
	// A string representing the last page of results received
	Cursor string
	// The requested number of results in a page
	BatchResultSize int
	// The slice of results from the last request to the discover page
	Results []Result
	// The number of results received in the response to the last request
	TotalResultCount int
}

/*
Initializes a new pager with defaults from the given tags
*/
func NewPagerFromTags(tags []types.Tag) Pager {
	return Pager{
		Tags:             tags,
		Cursor:           "*",
		BatchResultSize:  DEFAULT_BATCH_RESULT_SIZE,
		TotalResultCount: -1,
	}
}

/*
Returns a new request based on the given client, using the given tags, and the presets defined in the Pager
*/
func (p Pager) newRequestFromTags(client *req.Client, tags []types.Tag) *req.Request {
	request := client.R()

	requestBody := InitRequestBodyFromTags(tags)
	requestBody.Size = p.BatchResultSize
	request.SetBodyJsonMarshal(
		requestBody,
	)

	tagURLString := ""
	for _, tag := range tags {
		tagURLString += "+" + tag.Slug
	}
	req.SetHeader("referer", DISCOVER_PAGE_REFERER_URL+tagURLString)
	return request
}

/*
Makes the web request to the discover page using the Pager's values
*/
func (p Pager) getDiscoverPageForTags(tags []types.Tag) (output Response, err error) {
	client := req.C()
	client.ImpersonateChrome()

	resp, err := p.newRequestFromTags(client, tags).Post(DISCOVER_PAGE_API_URL)
	if err != nil {
		return output, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		if resp.StatusCode == 429 {
			time.Sleep(time.Duration(time.Second * 10))
			resp, err = p.newRequestFromTags(client, tags).Post(DISCOVER_PAGE_API_URL)
			if err != nil {
				return output, fmt.Errorf("request failed after getting status 429 and waiting: %e\n", err)
			}
		} else {
			return output, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String())
		}
	}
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

/*
Makes the web request to the discover page according to the current
values in Pager and updates Pager according to the results received
*/
func (p *Pager) GetNextPage() error {
	response, err := p.getDiscoverPageForTags(p.Tags)
	if err != nil {
		return fmt.Errorf("error getting discover page for tags %e", err)
	}
	p.Results = response.Results
	p.Cursor = response.Cursor
	if p.TotalResultCount < 0 {
		p.TotalResultCount = response.ResultCount
	}
	return nil
}

func (p *Pager) GetPagesWithProgress(startPage int, endPage int) (results []Result, err error) {
	for i := startPage; i <= endPage; i++ {
		pageIndicatorString := fmt.Sprintf("Requesting page %d", i)
		fmt.Fprintf(os.Stderr, "%s", pageIndicatorString)
		err = p.GetNextPage()
		if err != nil {
			return results, fmt.Errorf("error getting next page: %e", err)
		}
		results = append(results, p.Results...)
		fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", len(pageIndicatorString)))
	}
	return
}
