package models

import "time"

// Session carries the only copy of a new session token.
type Session struct {
	Token     string
	ExpiresAt time.Time
	Actor     Actor
}
