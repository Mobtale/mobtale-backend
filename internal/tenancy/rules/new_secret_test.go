package rules

import (
	"strings"
	"testing"
)

func TestNewSecretNamesEnvironmentAndIsUnique(t *testing.T) {
	a := NewSecret("live")
	b := NewSecret("live")
	if !strings.HasPrefix(a, "mts_live_") || len(a) != len("mts_live_")+2*secretRandomBytes {
		t.Fatalf("unexpected secret shape %q", a)
	}
	if a == b {
		t.Fatal("two secrets were equal")
	}
}
