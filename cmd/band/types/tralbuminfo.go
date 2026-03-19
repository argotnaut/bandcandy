package types

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

const (
	TRALBUM_ELEMENT_TAG       = "li" // The tag name of the HTML element that holds the track/album info
	TRALBUM_ELEMENT_URL_TAG   = "a"
	TRALBUM_ELEMENT_URL_ATTR  = "href"
	TRALBUM_ELEMENT_TITLE_TAG = "p"
	TRALBUM_ELEMENT_IMAGE_TAG = "img"
)

type TralbumInfo struct {
	ArtURL string `json:"art"`
	Title  string `json:"title"`
	URL    string `json:"url"`
}

func TralbumInfoFromHTML(root *html.Node) (output TralbumInfo, err error) {
	// Get tralbum page url (a path to be appended to the band page's URL)
	linkElement, err := core.GetElementsWithTagFromHTML(root, TRALBUM_ELEMENT_URL_TAG)
	if err != nil || len(linkElement) < 1 {
		return output, fmt.Errorf("error finding link in tralbum element: %e", err)
	}
	output.URL, err = core.GetValueFromAttribute(linkElement[0], TRALBUM_ELEMENT_URL_ATTR)
	if err != nil {
		return output, fmt.Errorf("error getting the link string from the link element: %e", err)
	}
	// Get the art url
	artElement, err := core.GetElementsWithTagFromHTML(root, TRALBUM_ELEMENT_IMAGE_TAG)
	if err != nil || len(artElement) < 1 {
		return output, fmt.Errorf("error finding art image in tralbum element: %e", err)
	}
	output.ArtURL, err = core.GetValueFromAttribute(artElement[0], TRALBUM_ELEMENT_IMAGE_ATTR)
	if err != nil {
		return output, fmt.Errorf("error getting the link string from the art element: %e", err)
	}
	// Get the tralbum title
	titleElements, err := core.GetElementsWithTagFromHTML(root, TRALBUM_ELEMENT_TITLE_TAG)
	if err != nil || len(titleElements) < 1 || titleElements[0] == nil || titleElements[0].FirstChild == nil {
		return output, fmt.Errorf("error finding art image in tralbum element: %e", err)
	}

	output.Title = strings.TrimSpace(
		html.UnescapeString(titleElements[0].FirstChild.Data),
	)
	return
}
