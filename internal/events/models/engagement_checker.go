package models

import "context"

// EngagementChecker returns the partner user who started an engagement, and
// false for an unknown id. It may be nil, and then no event is linked to an
// engagement.
type EngagementChecker interface {
	EngagementOwner(ctx context.Context, engagementID string) (string, bool, error)
}
