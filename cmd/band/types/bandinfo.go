package types

import (
	"bandcandy/bandcandy/core"
	"fmt"

	"golang.org/x/net/html"
)

const (
	TRALBUM_ELEMENT_IMAGE_ATTR    = "src"
	BIO_ID_VALUE                  = "bio-container"
	BIO_INFO                      = "band-name-location"
	BIO_INFO_TITLE_CLASS_VALUE    = "title"
	BIO_INFO_LOCATION_CLASS_VALUE = "location secondaryText"
	BIO_INFO_PHOTO_CLASS_VALUE    = "band-photo"
	MUSIC_GRID_ID                 = "music-grid" // The id of the HTML element that holds the track/album info
	MUSIC_GRID_TAG                = "ol"         // The tag name of the HTML element that holds the tralbum info list items
	BAND_LINKS_LIST_ID            = "band-links"
)

/*
A track's information as provided by a track or album page
*/
type BandInfo struct {
	Title     string        `json:"title"`
	URL       string        `json:"url"`
	ArtURL    string        `json:"art_url"`
	Location  string        `json:"location"`
	BandLinks []string      `json:"band_links"`
	Shows     []ShowInfo    `json:"shows"`
	Tralbums  []TralbumInfo `json:"music"`
}

type MusicGridNotFoundError error

func (b *BandInfo) getBandBioFromHTML(root *html.Node) (err error) {
	// Get band title from HTML
	bandTitleElement, err := core.GetElementWithClassFromHTML(root, BIO_INFO_TITLE_CLASS_VALUE)
	if err != nil || bandTitleElement == nil || bandTitleElement.FirstChild == nil {
		return fmt.Errorf("could not find band title in bio section: %e", err)
	}
	b.Title = bandTitleElement.FirstChild.Data
	// Get band location from HTML (if present)
	bandLocationElement, err := core.GetElementWithClassFromHTML(root, BIO_INFO_LOCATION_CLASS_VALUE)
	if err == nil && bandLocationElement != nil && bandLocationElement.FirstChild != nil {
		b.Location = bandLocationElement.FirstChild.Data
	}
	// Get band photo from HTML
	bandPhotoElement, err := core.GetElementWithClassFromHTML(root, BIO_INFO_PHOTO_CLASS_VALUE)
	if err != nil {
		return fmt.Errorf("could not find band photo in bio section: %e", err)
	}
	b.ArtURL, err = core.GetValueFromAttribute(bandPhotoElement, TRALBUM_ELEMENT_IMAGE_ATTR)
	if err != nil {
		return fmt.Errorf("could not find band photo url in bio section: %e", err)
	}
	return nil
}

func (b *BandInfo) getBandShowsFromHTML(root *html.Node) (err error) {
	showography, err := core.GetElementWithIDFromHTML(root, SHOW_INFO_AREA_ID)
	if err != nil {
		return fmt.Errorf("error finding div for show list in HTML: %e", err)
	}
	showList, err := core.GetElementsWithTagFromHTML(showography, "ul")
	if err != nil || len(showList) < 1 {
		return fmt.Errorf("error finding the list of shows in the showography section: %e", err)
	}
	showListItems, err := core.GetElementsWithTagFromHTML(showList[0], "li")
	if err != nil {
		return fmt.Errorf("error finding shows in show list: %e", err)
	}
	for i, showItem := range showListItems {
		newShow, err := getShowFromHTML(showItem)
		if err != nil {
			return fmt.Errorf("error parsing show %d: %e", i, err)
		}
		b.Shows = append(b.Shows, newShow)
	}
	return nil
}

func (b *BandInfo) getBandLinksFromHTML(root *html.Node) (err error) {
	bandLinksListElement, err := core.GetElementWithIDFromHTML(root, BAND_LINKS_LIST_ID)
	if err != nil || bandLinksListElement == nil {
		return fmt.Errorf("error getting band links list: %e", err)
	}
	bandLinkElements, err := core.GetElementsWithTagFromHTML(bandLinksListElement, "a")
	if err != nil {
		return fmt.Errorf("error getting anchor tags for band links: %e", err)
	}
	for i, bandLinkElement := range bandLinkElements {
		link, err := core.GetValueFromAttribute(bandLinkElement, "href")
		if err != nil {
			return fmt.Errorf("error getting href from band link %d: %e", i, err)
		}
		b.BandLinks = append(b.BandLinks, link)
	}
	return nil
}

func BandInfoFromHTML(root *html.Node) (output BandInfo, err error) {
	// Get band bio
	bioElement, err := core.GetElementWithIDFromHTML(root, BIO_ID_VALUE)
	if err != nil {
		return output, fmt.Errorf("could not find band bio section: %e", err)
	}
	err = output.getBandBioFromHTML(bioElement)
	if err != nil {
		return output, fmt.Errorf("error getting band bio from HTML: %e", err)
	}

	// Get band links (if present)
	output.getBandLinksFromHTML(root)
	// Get band shows (if present)
	output.getBandShowsFromHTML(root)

	// Get band music
	musicGridElement, err := core.GetElementWithIDFromHTML(root, MUSIC_GRID_ID)
	if err != nil {
		return output, MusicGridNotFoundError(fmt.Errorf("error finding music grid by id '%s': %e", MUSIC_GRID_ID, err))
	}
	tralbumElements, err := core.GetElementsWithTagFromHTML(musicGridElement, TRALBUM_ELEMENT_TAG)
	if err != nil || len(tralbumElements) < 1 {
		return output, fmt.Errorf("error finding tralbum elements in music grid: %e", err)
	}
	for i, tralbumInfo := range tralbumElements {
		newTralbum, err := TralbumInfoFromHTML(tralbumInfo)
		if err != nil {
			return output, fmt.Errorf("error parsing tralbum %d: %e", i, err)
		}
		output.Tralbums = append(output.Tralbums, newTralbum)
	}

	return
}
