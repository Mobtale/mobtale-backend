package config

import "time"

type Database struct {
	URL             string
	MaxConns        int32
	MaxConnIdleTime time.Duration
	PingTimeout     time.Duration
}
