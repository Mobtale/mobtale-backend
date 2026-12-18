package config

import "github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"

type SDK struct {
	// MinVersion is the oldest SDK the SDK routes accept.
	MinVersion sdkclient.Version
	// DeprecatedBelow, when set, marks SDKs older than it, though still
	// accepted, as deprecated: their publisher gets an sdk.deprecated
	// webhook. Nil turns the notice off.
	DeprecatedBelow *sdkclient.Version
}
