package models

// Theme is how the SDK draws gigs. Empty fields and a nil corner radius are
// left out of the response, so the SDK uses its own.
type Theme struct {
	Mode            string
	PrimaryColor    string
	BackgroundColor string
	TextColor       string
	FontFamily      string
	CornerRadiusPx  *int
}
