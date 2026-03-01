package types

/*
An image as represented by the responses from the discovery page
*/
type Image struct {
	ImageId int  `json:"image_id"`
	IsArt   bool `json:"is_art"`
}

/*
A price as represented by the responses from the discover page
*/
type Price struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
	IsMoney  bool   `json:"is_money"`
}

/*
A track as it appears in the discovery page results
*/
type Track struct {
	// The track's ID in Bandcamp
	Id int `json:"id"`
	// The name of the track
	Title string `json:"title"`
	// The name of the track's band
	BandName string `json:"band_name"`
	// The ID of the track's band in Bandcamp
	BandId int `json:"band_id"`
	// The URL at which the track can be streamed
	StreamUrl string `json:"stream_url"`
	// Duration of the track in seconds
	Duration float32 `json:"duration"`
}

/*
A result of the web request to the discover page
*/
type Result struct {
	ItemId          int         `json:"item_id"`
	ItemType        string      `json:"item_type"`
	ResultType      string      `json:"result_type"`
	Title           string      `json:"title"`
	ItemUrl         string      `json:"item_url"`
	PrimaryImage    Image       `json:"primary_image"`
	AddlImages      interface{} `json:"addl_images"`
	BandId          int         `json:"band_id"`
	AlbumArtist     interface{} `json:"album_artist"`
	BandName        string      `json:"band_name"`
	BandUrl         string      `json:"band_url"`
	IsFreeDownload  bool        `json:"is_free_download"`
	IsSetPrice      bool        `json:"is_set_price"`
	Price           Price       `json:"price"`
	BandGenreId     int         `json:"band_genre_id"`
	BandLocation    string      `json:"band_location"`
	FeaturedTrack   Track       `json:"featured_track"`
	IsAlbumPreorder bool        `json:"is_album_preorder"`
	ReleaseDate     string      `json:"release_date"`
	TrackCount      int         `json:"track_count"`
	Duration        float32     `json:"duration"`
	IsWishlisted    interface{} `json:"is_wishlisted"`
	IsOwned         interface{} `json:"is_owned"`
	PackageInfo     interface{} `json:"package_info"`
	BandImage       Image       `json:"band_image"`
	IsFollowingBand interface{} `json:"is_following_band"`
}
