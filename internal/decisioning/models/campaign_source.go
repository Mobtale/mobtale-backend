package models

import (
	"context"
	"time"
)

// CampaignSource gives the campaigns that may serve on a placement now. The
// campaigns module provides it; this module does not depend on it.
type CampaignSource interface {
	ServableCandidates(ctx context.Context, placementID string, now time.Time) ([]Candidate, error)
}
