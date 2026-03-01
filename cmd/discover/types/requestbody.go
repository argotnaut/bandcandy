package types

import "bandcandy/bandcandy/core/types"

const (
	DISCOVER_PAGE_RESULTS_SIZE = 60
)

/*
The request object used for the POST request to the discovery page
*/
type RequestBody struct {
	CategoryID int `json:"category_id"`
	// A slice of tag names with which to search for results
	TagNormNames []string    `json:"tag_norm_names"`
	GeonameID    int         `json:"geoname_id"`
	Slice        string      `json:"slice"`
	TimeFacetID  interface{} `json:"time_facet_id"`
	// The string representing which page was last received
	Cursor string `json:"cursor"`
	// The size of the results page
	Size int `json:"size"`
	// A slice of strings corresponding to the types of objects to be included in the search results
	IncludeResultTypes []string `json:"include_result_types"`
}

/*
Returns a RequestBody with defaults
*/
func InitRequestBody() RequestBody {
	return RequestBody{
		TagNormNames: []string{},
		Slice:        "top",
		Cursor:       "*",
		Size:         DISCOVER_PAGE_RESULTS_SIZE,
		IncludeResultTypes: []string{
			"a",
			"s",
		},
	}
}

/*
Returns a RequestBody with defaults, using the given tags to narrow the list of results
*/
func InitRequestBodyFromTags(tags []types.Tag) RequestBody {
	var tagNames []string
	for _, tag := range tags {
		tagNames = append(tagNames, tag.Slug)
	}
	output := InitRequestBody()
	output.TagNormNames = tagNames
	return output
}
