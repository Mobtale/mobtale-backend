package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestNextStatus(t *testing.T) {
	allowed := []struct{ from, action, to string }{
		{models.StatusDraft, models.ActionApprove, models.StatusActive},
		{models.StatusActive, models.ActionPause, models.StatusPaused},
		{models.StatusPaused, models.ActionResume, models.StatusActive},
		{models.StatusDraft, models.ActionEnd, models.StatusEnded},
		{models.StatusActive, models.ActionEnd, models.StatusEnded},
		{models.StatusPaused, models.ActionEnd, models.StatusEnded},
	}
	for _, tc := range allowed {
		if got, err := rules.NextStatus(tc.from, tc.action); err != nil || got != tc.to {
			t.Errorf("%s from %s: got %q, %v, want %s", tc.action, tc.from, got, err, tc.to)
		}
	}
	refused := []struct{ from, action string }{
		{models.StatusActive, models.ActionApprove},
		{models.StatusPaused, models.ActionApprove},
		{models.StatusDraft, models.ActionPause},
		{models.StatusPaused, models.ActionPause},
		{models.StatusDraft, models.ActionResume},
		{models.StatusActive, models.ActionResume},
		{models.StatusEnded, models.ActionApprove},
		{models.StatusEnded, models.ActionResume},
		{models.StatusEnded, models.ActionEnd},
	}
	for _, tc := range refused {
		_, err := rules.NextStatus(tc.from, tc.action)
		wantErr(t, tc.action+" from "+tc.from, err, models.ErrStatusConflict)
	}
	_, err := rules.NextStatus(models.StatusDraft, "delete")
	wantErr(t, "unknown action", err, models.ErrUnknownAction)
}
