package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// IsOnPace says whether one more engagement keeps the campaign inside its
// paced daily spend, counting what open deliveries already hold. A campaign
// with no daily budget is not paced, and the first engagement of the day is
// always allowed, so a slack smaller than the price cannot stop a campaign
// from starting.
func IsOnPace(c models.Candidate, heldPaise int64, now time.Time, loc *time.Location, slackBasisPoints int64) bool {
	if c.DailyBudgetPaise == nil || c.SpentTodayPaise+heldPaise == 0 {
		return true
	}
	start, end := DayBounds(now, loc)
	return c.SpentTodayPaise+heldPaise+c.PricePaise <= PacedSpendAllowance(*c.DailyBudgetPaise, now, start, end, slackBasisPoints)
}
