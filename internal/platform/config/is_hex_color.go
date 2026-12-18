package config

import "regexp"

// hexColor is the color format api/openapi.yaml allows, like #1A2B3C.
var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// isHexColorOrEmpty says whether a theme color may be served; empty means unset.
func isHexColorOrEmpty(v string) bool {
	return v == "" || hexColor.MatchString(v)
}
