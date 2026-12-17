package models

// Attempt is how one send went. StatusCode is 0 when no response arrived.
type Attempt struct {
	StatusCode int
	Error      string
}
