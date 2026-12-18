package rules

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

func TestNewTokenIsRandomAndHashed(t *testing.T) {
	a, b := NewToken(), NewToken()
	if a == b || !strings.HasPrefix(a, models.TokenPrefix) || len(a) != len(models.TokenPrefix)+2*tokenRandomBytes {
		t.Fatalf("tokens %q and %q are not unique random tokens", a, b)
	}
	if HashToken(a) == a || HashToken(a) != HashToken(a) || HashToken(a) == HashToken(b) {
		t.Fatal("HashToken must be stable, distinct per token and not the token itself")
	}
}
