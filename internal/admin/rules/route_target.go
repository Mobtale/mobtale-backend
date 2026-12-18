package rules

import "strings"

// RouteTarget pairs each {name} in a route pattern such as
// "POST /v1/admin/campaigns/{campaignId}/approve" with its value, as
// valueOf reads it from the request.
func RouteTarget(pattern string, valueOf func(name string) string) map[string]string {
	target := map[string]string{}
	for _, segment := range strings.Split(RoutePath(pattern), "/") {
		if !strings.HasPrefix(segment, "{") || !strings.HasSuffix(segment, "}") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimSuffix(segment[1:len(segment)-1], "..."), "$")
		if name != "" {
			target[name] = valueOf(name)
		}
	}
	return target
}
