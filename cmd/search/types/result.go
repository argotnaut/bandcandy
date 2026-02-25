package types

import (
	"bandcandy/bandcandy/core"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

type ObjectType string

const (
	TYPE_BAND  ObjectType = "b"
	TYPE_ALBUM ObjectType = "a"
	TYPE_TRACK ObjectType = "t"

	RESULT_METADATA_ATTRIBUTE = "data-search"
	ART_TAG                   = "img"
	ITEM_URL_CLASS            = "itemurl"
	SEARCH_RANK_PARAM_NAME    = "search_rank"
	HEADING_CLASS_NAME        = "heading"
	SUBHEADING_CLASS_NAME     = "subhead"
	RELEASED_CLASS_NAME       = "released"
	GENRE_CLASS_NAME          = "genre"
	TAGS_CLASS_NAME           = "tags data-search"
)

type Result struct {
	Type       ObjectType
	BandcampID int
	SearchRank int
	ArtURL     string
	ItemURL    string
	Heading    string
	Subheading string
	Detail     string
	Tags       []string
} // TODO: This will need to be expanded for detail, as artists, albums, and tracks all have different information displayed in the search page for them

/*
Sets the Result's ItemURL and SearchRank from the result list item
*/
func (r *Result) ingestItemURLDiv(doc *html.Node) error {
	itemURLDiv, err := core.GetElementWithClassFromHTML(doc, ITEM_URL_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", ITEM_URL_CLASS, err)
	}
	itemURLAs, err := core.GetElementsWithTagFromHTML(itemURLDiv, "a")
	if err != nil || len(itemURLAs) < 1 {
		return fmt.Errorf("error finding element with tag %s in response HTML: %e", "a", err)
	}
	itemLinkEscaped, err := core.GetValueFromAttribute(itemURLAs[0], "href")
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
	artDivs, err := core.GetElementsWithTagFromHTML(doc, ART_TAG)
	if err != nil || len(artDivs) < 1 {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", OUTER_RESULT_LI_CLASS, err)
	}
	r.ArtURL, err = core.GetValueFromAttribute(artDivs[0], "src")
	if err != nil {
		return fmt.Errorf("error finding %s on art img %e", "src", err)
	}
	return nil
}

/*
Sets the Result's Type and BandcampID from the result list item
*/
func (r *Result) ingestMetaDataAttribute(doc *html.Node) error {
	escapedDataSearchString, err := core.GetValueFromAttribute(doc, RESULT_METADATA_ATTRIBUTE)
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

func (r *Result) ingestHeading(doc *html.Node) error {
	headingElement, err := core.GetElementWithClassFromHTML(doc, HEADING_CLASS_NAME)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", HEADING_CLASS_NAME, err)
	}
	anchorElements, err := core.GetElementsWithTagFromHTML(headingElement, "a")
	if err != nil || len(anchorElements) < 1 {
		return fmt.Errorf("error finding element with tag %s in heading element HTML: %e", "a", err)
	}
	r.Heading = strings.TrimSpace(anchorElements[0].FirstChild.Data)
	return nil
}

func (r *Result) ingestSubHeading(doc *html.Node) error {
	subHeadingElement, err := core.GetElementWithClassFromHTML(doc, SUBHEADING_CLASS_NAME)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", SUBHEADING_CLASS_NAME, err)
	}
	r.Subheading = strings.ReplaceAll(
		strings.TrimSpace(subHeadingElement.FirstChild.Data),
		"\n",
		"",
	) // ASSUME: subHeadingElement is expected to be a 'div' which contains text
	return nil
}

func (r *Result) ingestDetail(doc *html.Node) error {
	detailElement, err := core.GetElementWithClassFromHTML(doc, GENRE_CLASS_NAME)
	if err != nil {
		detailElement, err = core.GetElementWithClassFromHTML(doc, RELEASED_CLASS_NAME)
		if err != nil {
			return fmt.Errorf("error finding div with class %s or %s in response HTML: %e", GENRE_CLASS_NAME, RELEASED_CLASS_NAME, err)
		}
	}
	r.Detail = strings.TrimSpace(detailElement.FirstChild.Data) // ASSUME: detailElement is expected to be a 'div' which contains text
	return nil
}

func (r *Result) ingestTags(doc *html.Node) {
	tagsElement, err := core.GetElementWithClassFromHTML(doc, TAGS_CLASS_NAME)
	if err == nil {
		tagsString := strings.TrimSpace(tagsElement.FirstChild.Data) // ASSUME: tagsElement is expected to be a 'div' with a nested 'a' which contains text
		tagsString = strings.Replace(tagsString, "tags:", "", 1)
		for _, tagString := range strings.Split(tagsString, ",") {
			r.Tags = append(r.Tags, strings.TrimSpace(tagString))
		}
	}
}

func (r *Result) GetResultFromHTML(doc *html.Node) error {
	// Get metadata attribute string
	outerLI, err := core.GetElementWithClassFromHTML(doc, OUTER_RESULT_LI_CLASS)
	if err != nil {
		return fmt.Errorf("error finding div with class %s in response HTML: %e", OUTER_RESULT_LI_CLASS, err)
	}
	// Get type and bandcamp ID from metadata attribute
	err = r.ingestMetaDataAttribute(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting metadata attribute: %e", err)
	}
	// Get art url from art img element
	err = r.ingestArtTag(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting art tag: %e", err)
	}
	// Get item URL and search rank from "itemurl" div
	err = r.ingestItemURLDiv(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting item URL: %e", err)
	}
	err = r.ingestHeading(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting item heading: %e", err)
	}
	err = r.ingestSubHeading(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting item subheading: %e", err)
	}
	err = r.ingestDetail(outerLI)
	if err != nil {
		return fmt.Errorf("error ingesting item genre/release date: %e", err)
	}
	r.ingestTags(outerLI)

	return nil
}
