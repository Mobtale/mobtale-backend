package models

// DeliveryCounts says what one delivery run did with the events it took.
type DeliveryCounts struct {
	Delivered int
	Retried   int
	Failed    int
	Skipped   int
}
