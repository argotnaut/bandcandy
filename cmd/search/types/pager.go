package types

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/imroc/req/v3"
	"golang.org/x/net/html"
)

const (
	SEARCH_PAGE_URL           = "https://bandcamp.com/search"
	OUTER_RESULT_LI_CLASS     = "searchresult data-search"
	RESULT_METADATA_ATTRIBUTE = "data-search"
	RESULTS_CLASS             = "result-items"
	ART_TAG                   = "img"
	ITEM_URL_CLASS            = "itemurl"
	PAGE_LIST_CLASS           = "pagelist"
	SEARCH_RANK_PARAM_NAME    = "search_rank"
)

type Pager struct {
	CurrentPage int
	pageCount   int
	Results     []Result
	Type        ObjectType
	SearchTerm  string
}

func NewPagerFromSearchTerm(term string) Pager {
	return Pager{
		SearchTerm: term,
	}
}

func (p Pager) GetPageCount() int {
	return p.pageCount
}

func (p Pager) getSearchPage(term string, itemType ObjectType, page int) (io.Reader, error) {
	client := req.C()
	client.ImpersonateChrome()
	request := client.R()
	request.SetURL(SEARCH_PAGE_URL)
	request.AddQueryParam("q", term)
	request.AddQueryParam("item_type", string(itemType))
	request.AddQueryParam("page", strconv.Itoa(page))

	// request.SetHeader("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	request.SetHeader("accept-language", "en-US,en;q=0.8")
	request.SetHeader("sec-fetch-dest", "document")
	request.SetHeader("sec-fetch-mode", "navigate")
	request.SetHeader("sec-fetch-site", "same-origin")
	request.SetHeader("sec-fetch-user", "?1")
	request.SetHeader("sec-gpc", "1")
	request.SetHeader("upgrade-insecure-requests", "1")
	request.SetHeader("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")
	request.SetHeader("Cookie", "BACKENDID3=c2flexocentral-cz8k-4")
	resp, err := request.Get(SEARCH_PAGE_URL)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}

	return resp.Body, nil
}

func getElementWithClassFromHTML(doc *html.Node, class string) (output *html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		classAttrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
			return a.Key == "class"
		})

		// look for an element with the correct id
		if classAttrIdx > -1 && node.Attr[classAttrIdx].Val == class {
			output = node
			return // base case
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if output == nil {
		err = fmt.Errorf("no elements with class '%s' found in HTML: %e", class, err)
	}
	return
}

func getElementsWithTagFromHTML(doc *html.Node, data string) (output []*html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		if node.Data == data {
			output = append(output, node)
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if len(output) < 1 {
		err = fmt.Errorf("no elements with tag name found in HTML")
	}
	return
}

func getValueFromAttribute(doc *html.Node, attrName string) (output string, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		// look for the given attribute on that element
		attrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
			return a.Key == attrName
		})
		if attrIdx > -1 {
			output = node.Attr[attrIdx].Val
			return // base case
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if output == "" {
		return output, fmt.Errorf("no elements with attribute %s found in HTML: %e", attrName, err)
	}
	return
}

func (p *Pager) getResultsFromHTML(doc *html.Node) error {
	// Get the HTML element that contains the li that represent results
	resultsSection, err := getElementWithClassFromHTML(doc, RESULTS_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", RESULTS_CLASS, err)
	}
	// From the above, get all the li elements
	resultListItems, err := getElementsWithTagFromHTML(resultsSection, "li")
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

func (p *Pager) getPageCountFromHTML(doc *html.Node) error {
	// Get the HTML element that contains the li that represent results
	resultsSection, err := getElementWithClassFromHTML(doc, PAGE_LIST_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", PAGE_LIST_CLASS, err)
	}
	// From the above, get all the li elements
	pageListItems, err := getElementsWithTagFromHTML(resultsSection, "li")
	if err != nil {
		return fmt.Errorf("error finding element with tag %s in result HTML: %e", "li", err)
	}
	if len(pageListItems) < 1 {
		return fmt.Errorf("no page list items found in HTML: %e", err)
	}
	lastPageNumElement := pageListItems[len(pageListItems)-1]
	lastPageNumLinkElements, err := getElementsWithTagFromHTML(lastPageNumElement, "a")
	if err != nil || len(lastPageNumLinkElements) < 1 {
		return fmt.Errorf("error finding 'a' element within last page number 'li': %e", err)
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

func (p *Pager) GetNextPage() error {
	p.CurrentPage += 1
	err := p.GetCurrentPage()
	if err != nil {
		return fmt.Errorf("error getting page %d: %e", p.CurrentPage, err)
	}
	return nil
}
