package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCanServe(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	paise := func(v int64) *int64 { return &v }
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	serving := func() models.Campaign {
		return models.Campaign{Status: models.StatusActive, PricePaise: 1000, BudgetPaise: 5000, StartsAt: now.Add(-time.Hour)}
	}
	cases := []struct {
		name   string
		change func(*models.Campaign)
		want   bool
	}{
		{"active, funded, no caps", func(*models.Campaign) {}, true},
		{"paused", func(c *models.Campaign) { c.Status = models.StatusPaused }, false},
		{"draft", func(c *models.Campaign) { c.Status = models.StatusDraft }, false},
		{"not started yet", func(c *models.Campaign) { c.StartsAt = now.Add(time.Minute) }, false},
		{"starts right now", func(c *models.Campaign) { c.StartsAt = now }, true},
		{"ended by time", func(c *models.Campaign) { c.EndsAt = at(0) }, false},
		{"ends later", func(c *models.Campaign) { c.EndsAt = at(time.Minute) }, true},
		{"budget one paisa short", func(c *models.Campaign) { c.BudgetPaise = 999 }, false},
		{"budget exactly one engagement", func(c *models.Campaign) { c.BudgetPaise = 1000 }, true},
		{"daily budget has room", func(c *models.Campaign) { c.DailyBudgetPaise = paise(3000); c.SpentTodayPaise = 2000 }, true},
		{"daily budget one paisa short", func(c *models.Campaign) { c.DailyBudgetPaise = paise(3000); c.SpentTodayPaise = 2001 }, false},
		{"daily budget used up", func(c *models.Campaign) { c.DailyBudgetPaise = paise(3000); c.SpentTodayPaise = 3000 }, false},
	}
	for _, tc := range cases {
		c := serving()
		tc.change(&c)
		if got := rules.CanServe(c, now); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
