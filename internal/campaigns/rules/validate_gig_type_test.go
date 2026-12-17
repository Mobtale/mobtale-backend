package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestValidateGigType(t *testing.T) {
	if err := rules.ValidateGigType("video_poll"); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "unknown", rules.ValidateGigType("banner"), models.ErrInvalidGigType)
}
