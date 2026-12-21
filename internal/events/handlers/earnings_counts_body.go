package handlers

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

type earningsCountsBody struct {
	Verified      int64 `json:"verified"`
	Reversed      int64 `json:"reversed"`
	EarnedPaise   int64 `json:"earnedPaise"`
	ReversedPaise int64 `json:"reversedPaise"`
	// Absent when nothing was verified.
	EarnedPerVerifiedPaise *int64 `json:"earnedPerVerifiedPaise,omitempty"`
}

func newEarningsCountsBody(c models.EarningsCounts) earningsCountsBody {
	body := earningsCountsBody{Verified: c.Verified, Reversed: c.Reversed, EarnedPaise: c.EarnedPaise, ReversedPaise: c.ReversedPaise}
	if perVerified, ok := rules.PerUnitPaise(c.EarnedPaise, c.Verified, 1); ok {
		body.EarnedPerVerifiedPaise = &perVerified
	}
	return body
}
