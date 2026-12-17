package sdkclient

import (
	"errors"
	"testing"
)

func TestParseVersion(t *testing.T) {
	good := map[string]Version{
		"1.2.3":         {1, 2, 3, ""},
		"0.0.0":         {0, 0, 0, ""},
		"10.20.30-rc.1": {10, 20, 30, "rc.1"},
	}
	for s, want := range good {
		got, err := ParseVersion(s)
		if err != nil || got != want {
			t.Errorf("%q: got %+v, %v; want %+v", s, got, err, want)
		}
	}
	for _, s := range []string{"", "1", "1.2", "1.2.3.4", "v1.2.3", "1.02.3", "1.-2.3", "1.2.3-", "a.b.c", " 1.2.3"} {
		if _, err := ParseVersion(s); !errors.Is(err, ErrInvalidVersion) {
			t.Errorf("%q: err = %v, want ErrInvalidVersion", s, err)
		}
	}
}

func TestVersionLess(t *testing.T) {
	ordered := []string{"0.9.9", "1.0.0-beta.1", "1.0.0-beta.2", "1.0.0", "1.0.1", "1.1.0", "2.0.0"}
	for i := range ordered {
		for j := range ordered {
			a, _ := ParseVersion(ordered[i])
			b, _ := ParseVersion(ordered[j])
			if got := a.Less(b); got != (i < j) {
				t.Errorf("%s < %s = %v, want %v", ordered[i], ordered[j], got, i < j)
			}
		}
	}
}
