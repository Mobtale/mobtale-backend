package models

import "context"

// DeprecationNotifier tells a publisher that one of its apps runs a
// deprecated SDK. Telling it twice about the same app, platform and version
// must be harmless.
type DeprecationNotifier interface {
	SDKDeprecated(ctx context.Context, d Deprecation) error
}
