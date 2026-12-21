package rules

import "unicode"

const (
	zeroWidthNonJoiner = '\u200c'
	zeroWidthJoiner    = '\u200d'
)

// isHiddenCharacter is a control or formatting character, such as a
// right-to-left override, that would make a name or address read differently
// to whoever copies it into a bank transfer. The two joiners stay allowed,
// since Indic scripts use them to shape letters.
func isHiddenCharacter(r rune) bool {
	if r == zeroWidthNonJoiner || r == zeroWidthJoiner {
		return false
	}
	return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
}
