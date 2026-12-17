package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/verification/repository"
)

// EngagementOwner returns the partner user who started an engagement, and
// false for an unknown id. Events use it to link a report to its engagement.
func (v *Verification) EngagementOwner(ctx context.Context, engagementID string) (string, bool, error) {
	return repository.FindEngagementOwner(ctx, v.pool, engagementID)
}
