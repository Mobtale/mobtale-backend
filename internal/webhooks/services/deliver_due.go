package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/repository"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
)

// DeliverDue sends up to limit events that are due, one at a time. Each is
// claimed alone, so its lease only has to cover one send.
func (w *Webhooks) DeliverDue(ctx context.Context, now func() time.Time, limit int) (models.DeliveryCounts, error) {
	var counts models.DeliveryCounts
	for range limit {
		at := now()
		claimed, err := repository.ClaimDueEvents(ctx, w.pool, at, at.Add(w.settings.Lease), 1)
		if err != nil {
			return counts, fmt.Errorf("claim webhook events: %w", err)
		}
		if len(claimed) == 0 {
			return counts, nil
		}
		if err := w.deliver(ctx, claimed[0], now, &counts); err != nil {
			return counts, err
		}
	}
	return counts, nil
}

func (w *Webhooks) deliver(ctx context.Context, e models.Event, now func() time.Time, counts *models.DeliveryCounts) error {
	endpoint, found, err := repository.FindActiveEndpoint(ctx, w.pool, e.PublisherID, e.Environment)
	if err != nil {
		return fmt.Errorf("find webhook endpoint: %w", err)
	}
	if !found {
		counts.Skipped++
		return repository.FinishEvent(ctx, w.pool, e.ID, models.StatusSkipped, e.Attempts, models.Attempt{}, now())
	}
	attempt := w.send(ctx, endpoint, e, now())
	attempts := e.Attempts + 1
	at := now()
	switch {
	case rules.IsDelivered(attempt.StatusCode):
		counts.Delivered++
		return repository.FinishEvent(ctx, w.pool, e.ID, models.StatusDelivered, attempts, attempt, at)
	case attempts >= w.settings.MaxAttempts:
		counts.Failed++
		return repository.FinishEvent(ctx, w.pool, e.ID, models.StatusFailed, attempts, attempt, at)
	default:
		counts.Retried++
		return repository.RetryEvent(ctx, w.pool, e.ID, attempts, attempt, rules.RetryAt(attempts, w.settings.RetryBase, w.settings.RetryMax, at))
	}
}

func (w *Webhooks) send(ctx context.Context, endpoint models.Endpoint, e models.Event, at time.Time) models.Attempt {
	sendCtx, cancel := context.WithTimeout(ctx, w.settings.Timeout)
	defer cancel()
	secret := rules.EndpointSecret(w.settings.SigningKey, endpoint.ID)
	status, err := w.sender.Send(sendCtx, models.Outgoing{
		URL:     endpoint.URL,
		Body:    e.Body,
		Headers: rules.SignedHeaders(secret, e.ID, e.Body, at),
	})
	if err != nil {
		return models.Attempt{StatusCode: 0, Error: rules.TruncateError(err.Error())}
	}
	if !rules.IsDelivered(status) {
		return models.Attempt{StatusCode: status, Error: fmt.Sprintf("partner answered %d", status)}
	}
	return models.Attempt{StatusCode: status}
}
