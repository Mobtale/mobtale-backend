package models

type Placement struct {
	ID       string
	AppID    string
	GigTypes []string
	// Paused placements get no gigs.
	Paused bool
}
