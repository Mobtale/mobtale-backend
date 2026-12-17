package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/repository"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
)

// Enqueue writes an event to the outbox in the caller's transaction, so it
// is sent only if that transaction commits. The same dedupe key twice is
// written once.
func (w *Webhooks) Enqueue(ctx context.Context, tx pgx.Tx, e models.NewEvent, now time.Time) error {
	id := rules.NewEventID()
	body, err := rules.EventBody(id, e.Type, now, e.Data)
	if err != nil {
		return fmt.Errorf("webhook body: %w", err)
	}
	if err := repository.InsertEvent(ctx, tx, id, e.PublisherID, e.Environment, e.Type, e.DedupeKey, body, now); err != nil {
		return fmt.Errorf("write webhook event: %w", err)
	}
	return nil
}
