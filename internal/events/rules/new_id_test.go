package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestNewID(t *testing.T) {
	a, b := rules.NewID(models.IDPrefixEvent), rules.NewID(models.IDPrefixEvent)
	if !strings.HasPrefix(a, "evt_") || len(a) != len("evt_")+24 || a == b {
		t.Fatalf("got %q and %q", a, b)
	}
}
