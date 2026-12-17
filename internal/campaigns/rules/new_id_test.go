package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestNewIDIsPrefixedAndUnique(t *testing.T) {
	a, b := rules.NewID("cmp_"), rules.NewID("cmp_")
	if !strings.HasPrefix(a, "cmp_") || len(a) != len("cmp_")+24 || a == b {
		t.Fatalf("ids %q, %q", a, b)
	}
}
