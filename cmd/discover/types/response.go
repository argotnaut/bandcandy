package types

/*
The response provided by the discovery page
*/
type Response struct {
	Results                 []Result    `json:"results"`
	ResultCount             int         `json:"result_count"`
	BatchResultCount        int         `json:"batch_result_count"`
	DiscoverSpecID          interface{} `json:"discover_spec_id"`
	IsFollowingDiscoverSpec interface{} `json:"is_following_discover_spec"`
	Cursor                  string      `json:"cursor"`
}
