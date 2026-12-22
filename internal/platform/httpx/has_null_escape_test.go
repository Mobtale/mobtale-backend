package httpx

import "testing"

func TestHasNullEscape(t *testing.T) {
	for _, c := range []struct {
		body string
		want bool
	}{
		{`{"name":"Acme"}`, false},
		{`{"name":"Ac\u0000me"}`, true},
		{`{"name\u0000":"Acme"}`, true},
		{`{"name":"Ac\\u0000me"}`, false},
		{`{"name":"Ac\\\u0000me"}`, true},
		{`{"name":"Ac\u00001"}`, true},
		{`{"name":"Ac\u0001me"}`, false},
		{`{"name":"\u20ac"}`, false},
		{`{"name":"\`, false},
	} {
		if got := hasNullEscape([]byte(c.body)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.body, got, c.want)
		}
	}
}
