package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestStopsServing(t *testing.T) {
	tests := []struct {
		from, next string
		want       bool
	}{
		{models.StatusActive, models.StatusPaused, true},
		{models.StatusActive, models.StatusEnded, true},
		{models.StatusPaused, models.StatusEnded, false},
		{models.StatusDraft, models.StatusEnded, false},
		{models.StatusPaused, models.StatusActive, false},
		{models.StatusDraft, models.StatusActive, false},
	}
	for _, tt := range tests {
		if got := rules.StopsServing(tt.from, tt.next); got != tt.want {
			t.Errorf("%s → %s: got %v, want %v", tt.from, tt.next, got, tt.want)
		}
	}
}
