package card

type CardInput struct {
	ImageURL    string
	Title       string
	Description string
	Tags        string
	Rating      string
}

type CardCreateParams struct {
	AuthorID    uint
	ImageURL    string
	Title       string
	Description string
	Tags        string
	Rating      int16
}
