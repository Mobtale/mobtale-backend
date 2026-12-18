package config

import "time"

type Redemption struct {
	// TTL is how long reserved credits stay held for a partner order before
	// they are released if the order is not confirmed.
	TTL time.Duration
}
