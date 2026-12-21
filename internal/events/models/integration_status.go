package models

import "time"

// IntegrationStatus is what the server last heard from one app's SDK in one
// environment on one platform: the SDK version of the newest event, when it
// arrived, and how many events arrived within the recent window.
type IntegrationStatus struct {
	AppID        string
	AppName      string
	Environment  string
	Platform     string
	SDKVersion   string
	LastEventAt  time.Time
	RecentEvents int64
}
