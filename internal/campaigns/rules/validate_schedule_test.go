package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestValidateSchedule(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }

	if err := rules.ValidateSchedule(now.Add(-time.Hour), nil, now); err != nil {
		t.Errorf("open-ended, already started: %v", err)
	}
	if err := rules.ValidateSchedule(now, at(24*time.Hour), now); err != nil {
		t.Errorf("one day: %v", err)
	}
	wantErr(t, "no start", rules.ValidateSchedule(time.Time{}, nil, now), models.ErrInvalidSchedule)
	wantErr(t, "ends before it starts", rules.ValidateSchedule(now.Add(2*time.Hour), at(time.Hour), now), models.ErrInvalidSchedule)
	wantErr(t, "ends when it starts", rules.ValidateSchedule(now.Add(time.Hour), at(time.Hour), now), models.ErrInvalidSchedule)
	wantErr(t, "already over", rules.ValidateSchedule(now.Add(-2*time.Hour), at(-time.Hour), now), models.ErrInvalidSchedule)
}
