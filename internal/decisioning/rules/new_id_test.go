package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestNewIDHasPrefixAndIsUnique(t *testing.T) {
	a, b := rules.NewID(models.IDPrefixDelivery), rules.NewID(models.IDPrefixDelivery)
	if !strings.HasPrefix(a, models.IDPrefixDelivery) || a == b {
		t.Fatalf("got %q and %q", a, b)
	}
}
