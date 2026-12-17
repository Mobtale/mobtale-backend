package rules

import (
	"strings"
	"testing"
)

func TestNewIDHasPrefixAndIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		id := NewID("pub_")
		if !strings.HasPrefix(id, "pub_") || len(id) != len("pub_")+2*idRandomBytes {
			t.Fatalf("unexpected id %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
	}
}
