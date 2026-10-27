package types

type TralbumCurrentInfo struct {
	Title       string `json:"title"`
	PublishDate string `json:"publish_date"`
	BandId      int    `json:"band_id"`
	ReleaseDate string `json:"release_date"`
	Type        string `json:"type"`
}

/*
The information about an album/track provided from a album/track page
*/
type TralbumInfo struct {
	// Further information about the object such as Title, publication information, and object type
	Current TralbumCurrentInfo `json:"current"`
	// The track/album's artist
	Artist string `json:"artist"`
	// The object's type (track/album)
	ItemType string `json:"item_type"`
	// The object's bandcamp ID
	Id int `json:"id"`
	// A slice describing any associated tracks
	Trackinfo []TrackInfo `json:"trackinfo"`
	// The URL of the album's cover art image
	ArtURL string `json:"art_url"`
	// The URL of the track/album page
	URL string `json:"url"`
}
