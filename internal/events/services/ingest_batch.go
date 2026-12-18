package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// IngestBatch stores a batch of SDK events. It is all or nothing: an invalid
// event refuses the batch and nothing is stored. Events the session already
// sent, by sequence, are counted as duplicates and not stored again, so the
// SDK can resend a batch whose reply it never got.
func (s *Events) IngestBatch(ctx context.Context, r models.Requester, events []models.Event) (models.BatchResult, error) {
	properties, err := rules.CheckBatch(events, s.settings)
	if err != nil {
		return models.BatchResult{}, err
	}
	kept := rules.FirstBySequence(events)
	deliveryIDs, err := s.issuedDeliveryIDs(ctx, r, events, kept)
	if err != nil {
		return models.BatchResult{}, err
	}
	engagementIDs, err := s.ownedEngagementIDs(ctx, r, events, kept)
	if err != nil {
		return models.BatchResult{}, err
	}
	records := make([]models.EventRecord, len(kept))
	for n, i := range kept {
		e := events[i]
		records[n] = models.EventRecord{
			ID: rules.NewID(models.IDPrefixEvent), Sequence: *e.Sequence, SDKEventID: e.EventID, Name: e.Name,
			OccurredAt: e.OccurredAt, DeliveryID: deliveryIDs[e.DeliveryToken], EngagementID: e.EngagementID,
			LinkedEngagementID: engagementIDs[e.EngagementID], PropertiesJSON: properties[i],
		}
	}

	var accepted int
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Batches from one session take turns so the rate limit sees every
		// event already stored.
		if err := repository.LockSession(ctx, tx, r.SessionID); err != nil {
			return fmt.Errorf("lock session: %w", err)
		}
		recent, err := repository.CountRecentEvents(ctx, tx, r.SessionID, s.settings.RateWindow)
		if err != nil {
			return fmt.Errorf("count recent events: %w", err)
		}
		if err := rules.CheckRateLimit(recent, len(records), s.settings.SessionLimit, s.settings.RateWindow, time.Now()); err != nil {
			return err
		}
		accepted, err = repository.InsertEvents(ctx, tx, r, records)
		if err != nil {
			return fmt.Errorf("insert events: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.BatchResult{}, err
	}
	return models.BatchResult{Accepted: accepted, Duplicates: len(events) - accepted}, nil
}
