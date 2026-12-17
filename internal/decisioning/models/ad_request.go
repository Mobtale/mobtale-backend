package models

type AdRequest struct {
	PlacementID string
	// MaxGigs is nil when the SDK did not ask for a number.
	MaxGigs *int
}
