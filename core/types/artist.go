package types

type Artist struct {
	Name   string
	Albums []*Album
}

func (a *Artist) GetSongs() (output []Song) {
	for _, album := range a.Albums {
		if album != nil {
			output = append(output, album.Songs...)
		}
	}
	return
}
