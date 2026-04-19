package types

import "encoding/json"

type Album struct {
	Title  string
	Band   *Band
	Tracks []Track
	ArtURL string
}

func (album Album) MarshalJSON() ([]byte, error) {
	output := struct {
		Title  string  `json:"title"`
		Band   string  `json:"band"`
		ArtURL string  `json:"art_url"`
		Tracks []Track `json:"tracks"`
	}{
		Title:  album.Title,
		Band:   album.Band.Name,
		ArtURL: album.ArtURL,
		Tracks: album.Tracks,
	}
	return json.Marshal(output)
}
