package models

import "context"

// Sender posts a webhook and returns the response status. An error means no
// response arrived.
type Sender interface {
	Send(ctx context.Context, o Outgoing) (int, error)
}
