package rules

import "strings"

// IsLocalHostName reports whether a host name points at the machine itself
// or a private network by convention: localhost and names under .localhost,
// .local, .internal, .lan and .home.arpa.
func IsLocalHostName(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "localhost" {
		return true
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".lan", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}
