package types

import "encoding/json"

type Album struct {
	Title  string
	Band   *Band
	Tracks []Track
}

func (album Album) MarshalJSON() ([]byte, error) {
	output := struct {
		Title  string  `json:"title"`
		Band   string  `json:"band"`
		Tracks []Track `json:"tracks"`
	}{
		Title:  album.Title,
		Band:   album.Band.Name,
		Tracks: album.Tracks,
	}
	return json.Marshal(output)
}
