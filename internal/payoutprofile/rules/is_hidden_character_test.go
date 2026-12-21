package rules

import "testing"

func TestIsHiddenCharacter(t *testing.T) {
	for r, want := range map[rune]bool{
		'a': false, ' ': false, 'क': false, '\u200d': false, '\u200c': false,
		'\x00': true, '\x07': true, '\u202e': true, '\u2066': true, '\u200b': true, '\u200e': true, '\ufeff': true,
	} {
		if got := isHiddenCharacter(r); got != want {
			t.Errorf("%U: got %v, want %v", r, got, want)
		}
	}
}
