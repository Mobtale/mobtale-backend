package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestAcceptsGigType(t *testing.T) {
	p := models.Placement{GigTypes: []string{"app_install"}}
	if rules.AcceptsGigType(p, models.GigTypeVideoPoll) {
		t.Fatal("accepted a gig type the placement does not list")
	}
	p.GigTypes = append(p.GigTypes, models.GigTypeVideoPoll)
	if !rules.AcceptsGigType(p, models.GigTypeVideoPoll) {
		t.Fatal("refused a gig type the placement lists")
	}
}
