package types

type TralbumCurrentInfo struct {
	Title       string `json:"title"`
	PublishDate string `json:"publish_date"`
	BandId      int    `json:"band_id"`
	ReleaseDate string `json:"release_date"`
	Type        string `json:"type"`
}
