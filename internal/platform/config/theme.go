package config

// Theme is how the SDK draws gigs. Empty colors and font, and a nil corner
// radius, are left out so the SDK uses its own defaults.
type Theme struct {
	// Mode is light, dark or system.
	Mode            string
	PrimaryColor    string
	BackgroundColor string
	TextColor       string
	FontFamily      string
	CornerRadiusPx  *int
}
