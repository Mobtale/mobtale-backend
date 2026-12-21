package models

// NewInvite adds a dashboard user who signs in with Email and a password they
// set with the invite code.
type NewInvite struct {
	Name        string
	Email       string
	Role        string
	BrandID     string
	PublisherID string
	TeamRole    string
	InvitedBy   string
}
