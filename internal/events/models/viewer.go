package models

// Viewer is who reads the reports. A brand viewer sees only its campaigns'
// rows and a publisher viewer only its own apps' rows; an empty viewer, a
// super admin, sees every row.
type Viewer struct {
	BrandID     string
	PublisherID string
}
