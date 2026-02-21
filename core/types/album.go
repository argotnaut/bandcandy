package types

type Album struct {
	Title  string
	Artist *Artist
	Songs  []Song
}
