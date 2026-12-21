package models

// NewNotification is written once per DedupeKey; a second write with the same
// key changes nothing. Link is a dashboard path.
type NewNotification struct {
	Owner     Owner
	Kind      string
	Title     string
	Body      string
	Link      string
	DedupeKey string
}
