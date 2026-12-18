package httpx

import "time"

func NewCORSPolicy(origins []string, maxAge time.Duration) CORSPolicy {
	allowed := make(map[string]bool, len(origins))
	for _, origin := range origins {
		allowed[origin] = true
	}
	return CORSPolicy{origins: allowed, maxAge: maxAge}
}
