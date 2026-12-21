package models

// Actor is who is calling an admin or dashboard route.
type Actor struct {
	ID          string
	Name        string
	Role        string
	BrandID     string
	PublisherID string
	// TeamRole is owner, editor or viewer within the brand or publisher.
	TeamRole string
}
