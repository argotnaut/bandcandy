package types

type Band struct {
	Name   string
	Albums []*Album
}

func (b *Band) GetSongs() (output []Track) {
	for _, album := range b.Albums {
		if album != nil {
			output = append(output, album.Tracks...)
		}
	}
	return
}
