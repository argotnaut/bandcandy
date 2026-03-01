package types

import "fmt"

const (
	MP3_FILE_LINK_FIELD_NAME = "mp3-128"
)

/*
A track's information as provided by a track or album page
*/
type TrackInfo struct {
	Id                int               `json:"id"`
	TrackId           int               `json:"track_id"`
	File              map[string]string `json:"file"`
	Title             string            `json:"title"`
	EncodingsId       int               `json:"encodings_id"`
	LicenseType       int               `json:"license_type"`
	TrackNum          int               `json:"track_num"`
	AlbumPreorder     bool              `json:"album_preorder"`
	UnreleasedTrack   bool              `json:"unreleased_track"`
	TitleLink         string            `json:"title_link"`
	HasLyrics         bool              `json:"has_lyrics"`
	HasInfo           bool              `json:"has_info"`
	Streaming         int               `json:"streaming"`
	IsDownloadable    bool              `json:"is_downloadable"`
	FreeAlbumDownload bool              `json:"free_album_download"`
	Duration          float64           `json:"duration"`
	SizeofLyrics      int               `json:"sizeof_lyrics"`
	IsDraft           bool              `json:"is_draft"`
}

/*
Returns the link to the track's audio file
*/
func (t TrackInfo) GetFileLink() (string, error) {
	// Try to get the MP3 file link
	if mp3Link, ok := t.File[MP3_FILE_LINK_FIELD_NAME]; ok {
		return mp3Link, nil
	}
	// Failing that,  return the first file link in the map
	for _, link := range t.File {
		return link, nil
	}
	return "", fmt.Errorf("unable to find a file in the file struct")
}
