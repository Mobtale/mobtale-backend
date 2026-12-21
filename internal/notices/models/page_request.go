package models

// PageRequest asks for one page; an empty Cursor starts at the newest and a
// Limit of 0 means the default size.
type PageRequest struct {
	Cursor string
	Limit  int
}
