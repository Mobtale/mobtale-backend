package models

import "time"

// IssuedSession is returned once, when the session is created. Only a hash
// of Token is stored.
type IssuedSession struct {
	SessionID   string
	Token       string
	Environment string
	ExpiresAt   time.Time
}
