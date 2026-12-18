package rules

import "strings"

// RoutePath drops the method from a route pattern such as "POST /v1/admin/brands".
func RoutePath(pattern string) string {
	if i := strings.IndexByte(pattern, ' '); i >= 0 {
		return strings.TrimSpace(pattern[i+1:])
	}
	return pattern
}
