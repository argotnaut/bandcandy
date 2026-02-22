package types

type Response []TagSearchResult

type TagSearchResult struct {
	DisplayTagId int    `json:"display_tag_id"`
	Score        int    `json:"score"`
	Count        int    `json:"count"`
	NormName     string `json:"norm_name"`
	DisplayName  string `json:"display_name"`
}
