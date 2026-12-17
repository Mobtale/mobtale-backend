package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCleanName(t *testing.T) {
	if got, err := rules.CleanName("  Diwali Poll "); err != nil || got != "Diwali Poll" {
		t.Fatalf("got %q, %v", got, err)
	}
	for name, input := range map[string]string{"empty": "", "spaces": "   ", "too long": strings.Repeat("a", 121)} {
		_, err := rules.CleanName(input)
		wantErr(t, name, err, models.ErrInvalidName)
	}
}
