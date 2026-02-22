package types

type Response []TagSearchResult

/*
The result of a query to the tag searching API; the response
from the API is a JSON array of these results
*/
type TagSearchResult struct {
	// The Bandcamp ID of the tag
	DisplayTagId int `json:"display_tag_id"`
	// The score of this tag in the searching algorithm used by the API
	Score int `json:"score"`
	// The number of works using this tag
	Count int `json:"count"`
	// The formatting-normalized name of this tag
	NormName string `json:"norm_name"`
	// The name of this tag as displayed in the UI
	DisplayName string `json:"display_name"`
}
