package tags

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"testing"

	"golang.org/x/net/html"
)

func TestGetDiscoverPage(t *testing.T) {
	_, err := core.GetReaderFromURL(DISCOVER_PAGE_URL)
	if err != nil {
		t.Error(err)
	}
}

func TestGetDataBlobFromHTML(t *testing.T) {
	htmlPage, err := core.GetReaderFromURL(DISCOVER_PAGE_URL)
	if err != nil {
		t.Errorf("error making web request: %e", err)
	}
	root, err := html.Parse(htmlPage)
	if root == nil {
		err = fmt.Errorf("parsed HTML structure was nil")
	}
	if err != nil {
		t.Errorf("error parsing discover page HTML structure: %e", err)
	}
	_, err = getDataBlobFromHTML(root)
	if err != nil {
		t.Errorf("error getting tag data from discovery page: %e", err)
	}
}
