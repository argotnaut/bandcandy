package types

import (
	"bandcandy/bandcandy/core"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/imroc/req/v3"
	"golang.org/x/net/html"
)

const (
	SEARCH_PAGE_URL       = "https://bandcamp.com/search"
	OUTER_RESULT_LI_CLASS = "searchresult data-search"
	RESULTS_CLASS         = "result-items"
	PAGE_LIST_CLASS       = "pagelist"
)

/*
Manages the process of making successive web requests to the search page to get pages of results
*/
type Pager struct {
	// The index of the last page requested
	CurrentPage int
	// The number of pages available
	pageCount int
	// The slice of results from the last page requested
	Results []Result
	// The type of object being searched for (band/album/track)
	Type ObjectType
	// The term with which to search
	SearchTerm string
}

/*
Returns a new pager with default values and the given search term
*/
func NewPagerFromSearchTerm(term string) Pager {
	return Pager{
		SearchTerm: term,
	}
}

/*
Returns the number of response pages available for the search
*/
func (p Pager) GetPageCount() int {
	return p.pageCount
}

/*
Makes the web request to the search page and returns the bytes of the response
*/
func (p Pager) getSearchPage(term string, itemType ObjectType, page int) (io.Reader, error) {
	client := req.C()
	client.ImpersonateChrome()

	getNewRequest := func(term string, itemType ObjectType, page int) *req.Request {
		newRequest := client.R()
		newRequest.SetURL(SEARCH_PAGE_URL)
		newRequest.AddQueryParam("q", term)
		newRequest.AddQueryParam("item_type", string(itemType))
		newRequest.AddQueryParam("page", strconv.Itoa(page))
		return newRequest
	}

	req := getNewRequest(term, itemType, page)
	if req == nil {
		return nil, fmt.Errorf("failed to create request\n")
	}
	resp, err := req.Get(SEARCH_PAGE_URL)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	retryDuration := time.Duration(time.Second * 10)
	if !resp.IsSuccessState() {
		// return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
		if resp.StatusCode == 429 {
			time.Sleep(retryDuration)
			resp, err = req.Get(SEARCH_PAGE_URL)
			if err != nil {
				return resp.Body, fmt.Errorf("initial request failed after getting status 429 and waiting: %e\n", err)
			}
		} else {
			return resp.Body, fmt.Errorf("initial request blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String())
		}
	}
	req = getNewRequest(term, itemType, page).SetHeader("Cookie", strings.Split(resp.Header["Set-Cookie"][0], ";")[0])
	fmt.Printf("%+v\n", strings.Split(resp.Header["Set-Cookie"][0], ";")[0])
	resp, err = req.Get(SEARCH_PAGE_URL)

	return resp.Body, nil
}

/*
Parses the HTML of the search page response for results and page numbers
*/
func (p *Pager) getResultsFromHTML(doc *html.Node) error {
	// Get the HTML element that contains the li that represent results
	resultsSection, err := core.GetElementWithClassFromHTML(doc, RESULTS_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", RESULTS_CLASS, err)
	}
	// From the above, get all the li elements
	resultListItems, err := core.GetElementsWithTagFromHTML(resultsSection, "li")
	if err != nil {
		return fmt.Errorf("error finding element with tag %s in result HTML: %e", "li", err)
	}
	// Convert all the result li elements to Result structs
	var output []Result
	for i, resultListItem := range resultListItems {
		var newResult Result
		err = newResult.GetResultFromHTML(resultListItem)
		if err != nil {
			return fmt.Errorf("error parsing result number %d from HTML: %e", i, err)
		}
		output = append(output, newResult)
	}
	p.Results = output

	return nil
}

/*
Sets the Pager's page count based on the given HTML
*/
func (p *Pager) getPageCountFromHTML(doc *html.Node) error {
	// Get the HTML element that contains the li that represent results
	resultsSection, err := core.GetElementWithClassFromHTML(doc, PAGE_LIST_CLASS)
	if err != nil {
		p.pageCount = 1
		return nil
	}
	// From the above, get all the li elements
	pageListItems, err := core.GetElementsWithTagFromHTML(resultsSection, "li")
	if err != nil {
		return fmt.Errorf("error finding element with tag %s in result HTML: %e", "li", err)
	}
	if len(pageListItems) < 1 {
		return fmt.Errorf("no page list items found in HTML: %e", err)
	}
	lastPageNumElement := pageListItems[len(pageListItems)-1]
	lastPageNumLinkElements, err := core.GetElementsWithTagFromHTML(lastPageNumElement, "a")
	if err != nil || len(lastPageNumLinkElements) < 1 {
		/*
			If the last page number li is the selected one, it will
			have a 'span' instead of an 'a' tag
		*/
		lastPageNumLinkElements, err = core.GetElementsWithTagFromHTML(lastPageNumElement, "span")
		if err != nil || len(lastPageNumLinkElements) < 1 {
			return fmt.Errorf("error finding 'a' or 'span' element within last page number 'li': %e", err)
		}
	}
	lastPageNum := lastPageNumLinkElements[0].FirstChild.Data // ASSUME: these li elements should have only one child, an 'a' element with the page number within it

	p.pageCount, err = strconv.Atoi(lastPageNum)
	if err != nil {
		return fmt.Errorf("error converting last page number '%s' to int: %e", lastPageNum, err)
	}
	return nil
}

/*
Trims HTML up to the start of the results div
*/
func trimBadHTML(htmlBytes []byte) []byte {
	output := string(htmlBytes)
	resultsStartIdx := strings.Index(output, "<div class=\"results\">")
	if resultsStartIdx > -1 {
		output = output[resultsStartIdx:]
	}
	return []byte(output)
}

/*
Makes the web request to the search page and sets the
Pager.Results slice to the results parsed out of the response HTML
*/
func (p *Pager) GetCurrentPage() error {
	// Make web request to search page
	searchPageResp, err := p.getSearchPage(p.SearchTerm, p.Type, p.CurrentPage)
	if err != nil {
		return fmt.Errorf("error getting search page response: %e", err)
	}
	searchPageRespBytes, err := io.ReadAll(searchPageResp)
	if err != nil {
		return fmt.Errorf("error reading bytes from search page response: %e", err)
	}
	searchPageRespBytes = trimBadHTML(searchPageRespBytes)
	// Parse web response into HTML
	root, err := html.Parse(bytes.NewReader(searchPageRespBytes))
	if root == nil {
		err = fmt.Errorf("parsed search page response HTML structure was nil")
	}
	if err != nil {
		return fmt.Errorf("error parsing search page response HTML structure: %e", err)
	}
	// Scrape HTML into Response objects
	err = p.getResultsFromHTML(root)
	if err != nil {
		return fmt.Errorf("error getting results from search page HTML: %e", err)
	}
	err = p.getPageCountFromHTML(root)
	if err != nil {
		return fmt.Errorf("error getting page count from search page HTML: %e", err)
	}
	return nil
}

/*
Increments the Pager's page count by 1 then calls Pager.GetCurrentPage()
*/
func (p *Pager) GetNextPage() error {
	p.CurrentPage += 1
	err := p.GetCurrentPage()
	if err != nil {
		return fmt.Errorf("error getting page %d: %e", p.CurrentPage, err)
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
