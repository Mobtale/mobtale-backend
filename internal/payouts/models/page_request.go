package models

// PageRequest asks for one page of payouts. An empty Cursor starts at the
// newest; a Limit of 0 means the default size.
type PageRequest struct {
	Cursor string
	Limit  int
}
