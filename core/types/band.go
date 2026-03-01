package types

type Band struct {
	Name   string
	Albums []*Album
}

func (a *Band) GetTracks() (output []Track) {
	for _, album := range a.Albums {
		if album != nil {
			output = append(output, album.Tracks...)
		}
	}
	return
}
