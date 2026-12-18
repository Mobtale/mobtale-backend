package models

// Deprecation is one partner app still running an SDK that is accepted but
// older than the deprecation line.
type Deprecation struct {
	PublisherID     string
	AppID           string
	Environment     string
	Platform        string
	SDKVersion      string
	DeprecatedBelow string
	MinSDKVersion   string
}
