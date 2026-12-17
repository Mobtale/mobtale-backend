package app

import (
	"context"

	verificationservices "github.com/Mobtale/mobtale-backend/internal/verification/services"
)

// EventsEngagements lets events check whose engagement an engagementId names.
type EventsEngagements struct {
	Verification *verificationservices.Verification
}

func (e EventsEngagements) EngagementOwner(ctx context.Context, engagementID string) (string, bool, error) {
	return e.Verification.EngagementOwner(ctx, engagementID)
}
