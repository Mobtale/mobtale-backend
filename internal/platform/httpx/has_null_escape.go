package httpx

// hasNullEscape is whether a JSON body spells a null character as \u0000.
// Postgres refuses null characters in text and jsonb, so they never get past
// decoding. Escapes only occur inside JSON strings, so a byte scan is exact.
func hasNullEscape(body []byte) bool {
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' || i+1 >= len(body) {
			continue
		}
		i++
		if body[i] == 'u' && i+4 < len(body) && string(body[i+1:i+5]) == "0000" {
			return true
		}
	}
	return false
}
