package httpx

import (
	"net/http"
	"strings"
)

// hasNullCharacter is whether the path or the query string holds a null
// character, raw or percent-encoded.
func hasNullCharacter(r *http.Request) bool {
	return strings.ContainsRune(r.URL.Path, 0) || strings.Contains(strings.ToLower(r.URL.RawQuery), "%00") ||
		strings.ContainsRune(r.URL.RawQuery, 0)
}
