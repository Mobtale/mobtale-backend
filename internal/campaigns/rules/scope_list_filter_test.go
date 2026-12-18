package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestScopeListFilter(t *testing.T) {
	asked := models.ListFilter{BrandID: "brd_other", Status: "active", Limit: 5, Cursor: "c"}
	if got := rules.ScopeListFilter(asked, models.Viewer{}); got != asked {
		t.Errorf("a super admin: got %+v, want %+v", got, asked)
	}
	want := asked
	want.BrandID = "brd_mine"
	if got := rules.ScopeListFilter(asked, models.Viewer{BrandID: "brd_mine"}); got != want {
		t.Errorf("a brand: got %+v, want %+v", got, want)
	}
}
