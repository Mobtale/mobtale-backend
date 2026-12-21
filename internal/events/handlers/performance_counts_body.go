package handlers

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

type performanceCountsBody struct {
	Served      int64  `json:"served"`
	Impressions int64  `json:"impressions"`
	Starts      int64  `json:"starts"`
	Verified    int64  `json:"verified"`
	Reversed    int64  `json:"reversed"`
	Rejected    int64  `json:"rejected"`
	SpentPaise  *int64 `json:"spentPaise,omitempty"`
	CPVEPaise   *int64 `json:"cpvePaise,omitempty"`
}

func newPerformanceCountsBody(c models.PerformanceCounts, showMoney bool) performanceCountsBody {
	body := performanceCountsBody{Served: c.Served, Impressions: c.Impressions, Starts: c.Starts, Verified: c.Verified, Reversed: c.Reversed, Rejected: c.Rejected}
	if !showMoney {
		return body
	}
	spent := c.SpentPaise
	body.SpentPaise = &spent
	if cpve, ok := rules.CPVEPaise(c); ok {
		body.CPVEPaise = &cpve
	}
	return body
}
