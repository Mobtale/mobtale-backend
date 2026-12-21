package models

// Editor is the dashboard user changing a publisher's details.
type Editor struct {
	PublisherID string
	UserID      string
	UserName    string
	Owner       bool
}
