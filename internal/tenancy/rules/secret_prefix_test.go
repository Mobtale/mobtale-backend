package rules

import "testing"

func TestSecretPrefix(t *testing.T) {
	cases := []struct {
		secret, environment, want string
	}{
		{"mts_live_abcdef0123456789", "live", "mts_live_abcdef"},
		{"mts_sandbox_9876543210", "sandbox", "mts_sandbox_987654"},
		{"short", "live", "short"},
	}
	for _, c := range cases {
		if got := SecretPrefix(c.secret, c.environment); got != c.want {
			t.Errorf("SecretPrefix(%q) = %q, want %q", c.secret, got, c.want)
		}
	}
}
