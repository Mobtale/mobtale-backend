package sdkclient

import "testing"

func TestVersionStringRoundTrips(t *testing.T) {
	for _, s := range []string{"1.2.3", "0.0.0", "10.20.30-rc.1"} {
		v, err := ParseVersion(s)
		if err != nil || v.String() != s {
			t.Errorf("%q: got %q, %v", s, v.String(), err)
		}
	}
}
