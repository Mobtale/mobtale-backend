package config

import "time"

type Session struct {
	TTL          time.Duration
	RateWindow   time.Duration
	PerAppLimit  int
	PerUserLimit int
}
