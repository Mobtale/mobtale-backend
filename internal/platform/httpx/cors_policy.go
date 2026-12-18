package httpx

import "time"

// CORSPolicy says which browser origins may call a route. The zero value
// allows none, so routes stay closed to browsers unless an origin is set.
type CORSPolicy struct {
	origins map[string]bool
	maxAge  time.Duration
}
