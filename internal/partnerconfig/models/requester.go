package models

import "github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"

// Requester is the partner app a checked SDK session belongs to, with the SDK
// that made the request.
type Requester struct {
	PublisherID string
	AppID       string
	Environment string
	SDKVersion  sdkclient.Version
	Platform    string
}
