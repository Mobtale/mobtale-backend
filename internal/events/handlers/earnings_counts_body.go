package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type earningsCountsBody struct {
	Verified      int64 `json:"verified"`
	Reversed      int64 `json:"reversed"`
	EarnedPaise   int64 `json:"earnedPaise"`
	ReversedPaise int64 `json:"reversedPaise"`
}

func newEarningsCountsBody(c models.EarningsCounts) earningsCountsBody {
	return earningsCountsBody{Verified: c.Verified, Reversed: c.Reversed, EarnedPaise: c.EarnedPaise, ReversedPaise: c.ReversedPaise}
}
