package types

import "bandcandy/bandcandy/core/types"

type Image struct {
	ImageId int  `json:"image_id"`
	IsArt   bool `json:"is_art"`
}

type Price struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
	IsMoney  bool   `json:"is_money"`
}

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
	FeaturedTrack   types.Track `json:"featured_track"`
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
