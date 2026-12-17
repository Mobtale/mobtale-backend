package rules

import (
	"strings"
	"testing"
)

func TestNewTokenIsRandomAndHashed(t *testing.T) {
	a, b := NewToken(), NewToken()
	if a == b || !strings.HasPrefix(a, tokenPrefix) || len(a) != len(tokenPrefix)+2*tokenRandomBytes {
		t.Fatalf("tokens %q and %q are not unique random tokens", a, b)
	}
	if HashToken(a) == a || HashToken(a) != HashToken(a) || HashToken(a) == HashToken(b) {
		t.Fatal("HashToken must be stable, distinct per token and not the token itself")
	}
}
