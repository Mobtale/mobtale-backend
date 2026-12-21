package rules

import "strings"

// NormalizeInviteCode accepts a typed code in any case and with or without
// dashes and spaces, so it can be hashed the way it was issued.
func NormalizeInviteCode(code string) string {
	upper := strings.ToUpper(code)
	var b strings.Builder
	for _, r := range upper {
		if r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
