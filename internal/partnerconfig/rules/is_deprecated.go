package rules

import "github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"

// IsDeprecated reports whether an SDK is older than the deprecation line.
// With no line, nothing is deprecated.
func IsDeprecated(version sdkclient.Version, below *sdkclient.Version) bool {
	return below != nil && version.Less(*below)
}
