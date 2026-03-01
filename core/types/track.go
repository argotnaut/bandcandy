package types

import (
	"encoding/json"
	"time"
)

type Track struct {
	Title    string
	Duration time.Duration
	Link     string
	Album    *Album
	Band     *Band
}

func (track Track) MarshalJSON() ([]byte, error) {
	band := ""
	if track.Band != nil {
		band = track.Band.Name
	}
	album := ""
	if track.Album != nil {
		album = track.Album.Title
	}
	output := struct {
		Title    string        `json:"title"`
		Duration time.Duration `json:"duration"`
		Link     string        `json:"link"`
		Album    string        `json:"album"`
		Band     string        `json:"band"`
	}{
		Title:    track.Title,
		Duration: track.Duration,
		Link:     track.Link,
		Album:    album,
		Band:     band,
	}
	return json.Marshal(output)
}
