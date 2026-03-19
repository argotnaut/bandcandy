package types

import (
	"bandcandy/bandcandy/core"
	"fmt"

	"golang.org/x/net/html"
)

const (
	VENUE_TAG                   = "a"
	VENUE_LINK_ATTRIBUTE        = "href"
	SHOW_INFO_AREA_ID           = "showography"
	SHOW_ELEMENT_DATE_CLASS     = "showDate secondaryText"
	SHOW_ELEMENT_VENUE_CLASS    = "showVenue"
	SHOW_ELEMENT_LOCATION_CLASS = "showLoc secondaryText"
)

type Venue struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func VenuFromHTML(root *html.Node) (output Venue, err error) {
	venueElements, err := core.GetElementsWithTagFromHTML(root, VENUE_TAG)
	if err != nil || len(venueElements) < 1 || venueElements[0] == nil || venueElements[0].FirstChild == nil {
		return output, fmt.Errorf("could not find an '%s' tag in the given venue HTML: %e", VENUE_TAG, err)
	}
	output.URL, err = core.GetValueFromAttribute(venueElements[0], VENUE_LINK_ATTRIBUTE)
	if err != nil {
		return output, fmt.Errorf("could not find a venue %s in %s tag: %e", VENUE_LINK_ATTRIBUTE, VENUE_TAG, err)
	}
	output.Name = venueElements[0].FirstChild.Data
	return
}

type ShowInfo struct {
	Date     string `json:"date"`
	Venue    Venue  `json:"venue"`
	Location string `json:"location"`
}

func getShowFromHTML(root *html.Node) (output ShowInfo, err error) {
	showDateElement, err := core.GetElementWithClassFromHTML(root, SHOW_ELEMENT_DATE_CLASS)
	if err != nil || showDateElement == nil || showDateElement.FirstChild == nil {
		return output, fmt.Errorf("error getting showDateElement: %e", err)
	}
	showVenueElement, err := core.GetElementWithClassFromHTML(root, SHOW_ELEMENT_VENUE_CLASS)
	if err != nil || showVenueElement == nil {
		return output, fmt.Errorf("error getting showVenueElement: %e", err)
	}
	showLocationElement, err := core.GetElementWithClassFromHTML(root, SHOW_ELEMENT_LOCATION_CLASS)
	if err != nil || showLocationElement == nil || showLocationElement.FirstChild == nil {
		return output, fmt.Errorf("error getting showLocationElement: %e", err)
	}
	output.Date = showDateElement.FirstChild.Data
	newVenue, err := VenuFromHTML(showVenueElement)
	if err != nil {
		return output, fmt.Errorf("error creating venue object from html: %e", err)
	}
	output.Venue = newVenue
	output.Location = showLocationElement.FirstChild.Data
	return
}

func ShowsFromHTML(root *html.Node) (output []ShowInfo, err error) {
	showography, err := core.GetElementWithIDFromHTML(root, SHOW_INFO_AREA_ID)
	if err != nil {
		return output, fmt.Errorf("error finding div for show list in HTML: %e", err)
	}
	showList, err := core.GetElementsWithTagFromHTML(showography, "ul")
	if err != nil || len(showList) < 1 {
		return output, fmt.Errorf("error finding the list of shows in the showography section: %e", err)
	}
	showListItems, err := core.GetElementsWithTagFromHTML(showList[0], "li")
	if err != nil {
		return output, fmt.Errorf("error finding shows in show list: %e", err)
	}
	for i, showItem := range showListItems {
		newShow, err := getShowFromHTML(showItem)
		if err != nil {
			return output, fmt.Errorf("error parsing show %d: %e", i, err)
		}
		output = append(output, newShow)
	}
	return
}
