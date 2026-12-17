package models

// Event is an outbox row claimed for sending. Body is the exact JSON sent.
type Event struct {
	ID          string
	PublisherID string
	Environment string
	Type        string
	Body        []byte
	Attempts    int
}
