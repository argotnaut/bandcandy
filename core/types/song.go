package types

import "time"

type Song struct {
	Title    string
	Duration time.Duration
	Link     string
	Album    *Album
	Artist   *Artist
}
