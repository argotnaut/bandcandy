package types

import "bandcandy/bandcandy/core/types"

const (
	DISCOVER_PAGE_RESULTS_SIZE = 60
)

type RequestBody struct {
	CategoryID         int         `json:"category_id"`
	TagNormNames       []string    `json:"tag_norm_names"`
	GeonameID          int         `json:"geoname_id"`
	Slice              string      `json:"slice"`
	TimeFacetID        interface{} `json:"time_facet_id"`
	Cursor             string      `json:"cursor"`
	Size               int         `json:"size"`
	IncludeResultTypes []string    `json:"include_result_types"`
}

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

func InitRequestBodyFromTags(tags []types.Tag) RequestBody {
	var tagNames []string
	for _, tag := range tags {
		tagNames = append(tagNames, tag.Slug)
	}
	output := InitRequestBody()
	output.TagNormNames = tagNames
	return output
}
