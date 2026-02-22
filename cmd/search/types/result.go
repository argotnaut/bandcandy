package types

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"golang.org/x/net/html"
)

type ObjectType string

const (
	TYPE_BAND  ObjectType = "b"
	TYPE_ALBUM ObjectType = "a"
	TYPE_TRACK ObjectType = "t"
)

type Result struct {
	Type       ObjectType
	BandcampID int
	SearchRank int
	ArtURL     string
	ItemURL    string
} // TODO: This will need to be expanded for detail, as artists, albums, and tracks all have different information displayed in the search page for them

/*
Sets the Result's ItemURL and SearchRank from the result list item
*/
func (r *Result) ingestItemURLDiv(doc *html.Node) error {
	itemURLDiv, err := getElementWithClassFromHTML(doc, ITEM_URL_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", ITEM_URL_CLASS, err)
	}
	itemURLAs, err := getElementsWithTagFromHTML(itemURLDiv, "a")
	if err != nil || len(itemURLAs) < 1 {
		return fmt.Errorf("error finding element with tag %s in response HTML: %e", "a", err)
	}
	itemLinkEscaped, err := getValueFromAttribute(itemURLAs[0], "href")
	if err != nil {
		return fmt.Errorf("error finding %s on art img %e", "href", err)
	}
	itemLinkUnescaped := html.UnescapeString(itemLinkEscaped)
	itemLinkURL, err := url.Parse(itemLinkUnescaped)
	if err != nil {
		return fmt.Errorf("error parsing the url '%s': %e", itemLinkEscaped, err)
	}
	if itemLinkURL.Query().Has(SEARCH_RANK_PARAM_NAME) {
		searchRankString := itemLinkURL.Query().Get(SEARCH_RANK_PARAM_NAME)
		r.SearchRank, err = strconv.Atoi(searchRankString)
		if err != nil {
			return fmt.Errorf("error converting search rank string '%s' to num: %e", searchRankString, err)
		}
	} else {
		return fmt.Errorf("unable to find param %s in item URL '%s': %e", SEARCH_RANK_PARAM_NAME, itemLinkUnescaped, err)
	}
	r.ItemURL = itemURLAs[0].FirstChild.Data // ASSUME: this is expected to be the item URL, as 'a' tags here are expected to contain text
	return nil
}

/*
Sets the Result's ArtURL from the result list item
*/
func (r *Result) ingestArtTag(doc *html.Node) error {
	artDivs, err := getElementsWithTagFromHTML(doc, ART_TAG)
	if err != nil || len(artDivs) < 1 {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", OUTER_RESULT_LI_CLASS, err)
	}
	r.ArtURL, err = getValueFromAttribute(artDivs[0], "src")
	if err != nil {
		return fmt.Errorf("error finding %s on art img %e", "src", err)
	}
	return nil
}

/*
Sets the Result's Type and BandcampID from the result list item
*/
func (r *Result) ingestMetaDataAttribute(doc *html.Node) error {
	escapedDataSearchString, err := getValueFromAttribute(doc, RESULT_METADATA_ATTRIBUTE)
	if err != nil {
		return fmt.Errorf("error finding attribute name %s in HTML: %e", RESULT_METADATA_ATTRIBUTE, err)
	}
	unescapedDataSearchString := html.UnescapeString(escapedDataSearchString)
	var dataSearchStruct struct {
		Type ObjectType `json:"type"`
		ID   int        `json:"id"`
	}
	json.Unmarshal([]byte(unescapedDataSearchString), &dataSearchStruct)
	r.Type = ObjectType(dataSearchStruct.Type)
	r.BandcampID = dataSearchStruct.ID
	return nil
}

func (r *Result) GetResultFromHTML(doc *html.Node) error {
	// Get metadata attribute string
	outerLI, err := getElementWithClassFromHTML(doc, OUTER_RESULT_LI_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", OUTER_RESULT_LI_CLASS, err)
	}
	// Get type and bandcamp ID from metadata attribute
	r.ingestMetaDataAttribute(outerLI)
	// Get art url from art img element
	r.ingestArtTag(outerLI)
	// Get item URL and search rank from "itemurl" div
	r.ingestItemURLDiv(outerLI)
	return nil
}
