package types

import (
	"bandcandy/bandcandy/core/types"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/imroc/req/v3"
)

const (
	DISCOVER_PAGE_API_URL     = "https://bandcamp.com/api/discover/1/discover_web"
	DISCOVER_PAGE_REFERER_URL = "https://bandcamp.com/discover/"
	DISCOVER_METADATA_DIV_ID  = "DiscoverApp"
	DEFAULT_BATCH_RESULT_SIZE = 60
)

type Pager struct {
	Tags             []types.Tag
	Cursor           string
	BatchResultSize  int
	Results          []Result
	TotalResultCount int
}

func NewPagerFromTags(tags []types.Tag) Pager {
	return Pager{
		Tags:             tags,
		Cursor:           "*",
		BatchResultSize:  DEFAULT_BATCH_RESULT_SIZE,
		TotalResultCount: -1,
	}
}

func (p Pager) newRequestFromTags(client *req.Client, tags []types.Tag) *req.Request {
	request := client.R()

	requestBody := InitRequestBodyFromTags(tags)
	requestBody.Size = p.BatchResultSize
	request.SetBodyJsonMarshal(
		requestBody,
	)
	req.SetHeader("accept", "*/*")
	req.SetHeader("accept-language", "en-US,en;q=0.8")
	req.SetHeader("content-type", "application/json; charset=UTF-8")
	req.SetHeader("origin", "https://bandcamp.com")
	req.SetHeader("priority", "u=1, i")
	req.SetHeader("sec-ch-ua", "\"Not:A-Brand\";v=\"99\", \"Brave\";v=\"145\", \"Chromium\";v=\"145\"")
	req.SetHeader("sec-ch-ua-mobile", "?0")
	req.SetHeader("sec-ch-ua-platform", "\"Linux\"")
	req.SetHeader("sec-fetch-dest", "empty")
	req.SetHeader("sec-fetch-mode", "cors")
	req.SetHeader("sec-fetch-site", "same-origin")
	req.SetHeader("sec-gpc", "1")
	req.SetHeader("Cookie", "cookie_preferences={\"allow\":[]}")
	tagURLString := ""
	for _, tag := range tags {
		tagURLString += "+" + tag.Slug
	}
	req.SetHeader("referer", DISCOVER_PAGE_REFERER_URL+tagURLString)
	return request
}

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
