package models

// Viewer is who reads the campaigns. A brand viewer sees only its own
// campaigns; an empty viewer, a super admin, sees every brand's.
type Viewer struct {
	BrandID string
}
