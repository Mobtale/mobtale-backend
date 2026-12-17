package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestNeedsBudgetToServe(t *testing.T) {
	for action, want := range map[string]bool{
		models.ActionApprove: true,
		models.ActionResume:  true,
		models.ActionPause:   false,
		models.ActionEnd:     false,
	} {
		if got := rules.NeedsBudgetToServe(action); got != want {
			t.Errorf("%s: got %v, want %v", action, got, want)
		}
	}
}
