package types

type TralbumInfo struct {
	Current   TralbumCurrentInfo `json:"current"`
	Artist    string             `json:"artist"`
	ItemType  string             `json:"item_type"`
	Id        int                `json:"id"`
	Trackinfo []TrackInfo        `json:"trackinfo"`
	Url       string             `json:"url"`
}
