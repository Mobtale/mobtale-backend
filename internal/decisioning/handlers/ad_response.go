package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

type adResponse struct {
	Gigs        []gigResponse `json:"gigs"`
	EmptyReason string        `json:"emptyReason,omitempty"`
	RetryAt     *time.Time    `json:"retryAt,omitempty"`
}

func newAdResponse(d models.Decision) adResponse {
	gigs := make([]gigResponse, len(d.Gigs))
	for i, g := range d.Gigs {
		gigs[i] = newGigResponse(g)
	}
	return adResponse{Gigs: gigs, EmptyReason: d.EmptyReason, RetryAt: d.RetryAt}
}
