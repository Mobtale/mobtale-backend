package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestHasReachedCap(t *testing.T) {
	if rules.HasReachedCap(9, 10) || !rules.HasReachedCap(10, 10) || !rules.HasReachedCap(11, 10) {
		t.Fatal("cap is reached at the cap and above it")
	}
}
