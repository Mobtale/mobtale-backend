package models

// Viewer is the dashboard user reading notices: whose notifications they see
// and which announcements are for them.
type Viewer struct {
	UserID   string
	Owner    Owner
	Audience string
}
