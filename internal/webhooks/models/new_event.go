package models

// NewEvent is a change to report. DedupeKey is unique per change, so
// writing the same change twice sends it once.
type NewEvent struct {
	PublisherID string
	Environment string
	Type        string
	DedupeKey   string
	Data        map[string]any
}
