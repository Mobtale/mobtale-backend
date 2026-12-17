package models

type PostRequest struct {
	Kind           string
	IdempotencyKey string
	Entries        []Entry
	Metadata       map[string]any
}
