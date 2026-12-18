package models

type PublisherPage struct {
	Publishers []Publisher
	// NextAfter is the id to list after for the next page; empty on the last.
	NextAfter string
}
