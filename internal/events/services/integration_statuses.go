package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
)

// IntegrationStatuses says, for each app, environment and platform a
// publisher's SDK has sent events from, which SDK version it last ran, when
// its newest event arrived and how many arrived since now minus the recent window.
func (s *Events) IntegrationStatuses(ctx context.Context, publisherID string, now time.Time) ([]models.IntegrationStatus, error) {
	statuses, err := repository.FindIntegrationStatuses(ctx, s.pool, publisherID, now.Add(-s.settings.IntegrationRecentWindow))
	if err != nil {
		return nil, fmt.Errorf("find integration statuses: %w", err)
	}
	return statuses, nil
}
