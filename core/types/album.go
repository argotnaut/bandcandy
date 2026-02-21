package types

type Album struct {
	Title  string
	Band   *Band
	Tracks []Track
}
