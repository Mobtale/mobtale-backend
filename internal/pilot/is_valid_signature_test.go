package pilot

import "testing"

func TestIsValidSignature(t *testing.T) {
	body := []byte(`{"eventId":"evt_1"}`)
	good := testSignature("whsec_a", "1700000000", body)
	cases := []struct {
		name      string
		secret    string
		timestamp string
		body      []byte
		signature string
		want      bool
	}{
		{"matches", "whsec_a", "1700000000", body, good, true},
		{"other secret", "whsec_b", "1700000000", body, good, false},
		{"other timestamp", "whsec_a", "1700000001", body, good, false},
		{"changed body", "whsec_a", "1700000000", []byte(`{"eventId":"evt_2"}`), good, false},
		{"not hex", "whsec_a", "1700000000", body, "zz", false},
		{"empty", "whsec_a", "1700000000", body, "", false},
	}
	for _, c := range cases {
		if got := IsValidSignature(c.secret, c.timestamp, c.body, c.signature); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
