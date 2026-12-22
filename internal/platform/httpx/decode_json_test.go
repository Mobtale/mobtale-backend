package httpx

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	type body struct {
		Name string `json:"name"`
	}
	cases := []struct {
		raw     string
		wantErr bool
	}{
		{`{"name":"Acme"}`, false},
		{`{"name":"Acme","extra":1}`, true},
		{`{"name":"Acme"}{"name":"B"}`, true},
		{`not json`, true},
		{``, true},
		{`{"name":"` + strings.Repeat("a", 100) + `"}`, true},
		{`{"name":"Ac\u0000me"}`, true},
		{`{"name":"Ac\\u0000me"}`, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/", strings.NewReader(c.raw))
		var dst body
		err := DecodeJSON(httptest.NewRecorder(), r, 64, &dst)
		if c.wantErr != (err != nil) {
			t.Errorf("%q: err = %v", c.raw, err)
		}
		if err != nil && !errors.Is(err, ErrInvalidJSON) {
			t.Errorf("%q: unexpected error type %v", c.raw, err)
		}
	}
}
