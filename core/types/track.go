package types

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
