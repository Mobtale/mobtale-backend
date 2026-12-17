package models

import "fmt"

// InvalidEventError names the event, by its place in the batch, and what is
// wrong with it. The whole batch is refused so the SDK can fix and resend it.
type InvalidEventError struct {
	Index  int
	Reason string
}

func (e InvalidEventError) Error() string {
	return fmt.Sprintf("events[%d]: %s", e.Index, e.Reason)
}

func (e InvalidEventError) Is(target error) bool { return target == ErrInvalidEvent }
