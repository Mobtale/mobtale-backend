package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Same key + same entries returns the original result with Replayed=true.
// Same key + different entries returns ErrIdempotencyConflict.
// A failed post writes nothing and leaves the key free.
func (l *Ledger) Post(ctx context.Context, req models.PostRequest) (models.PostResult, error) {
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return models.PostResult{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	result, err := postIn(ctx, tx, req)
	if err != nil {
		return models.PostResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.PostResult{}, fmt.Errorf("commit: %w", err)
	}
	return result, nil
}

func metadataAsJSON(metadata map[string]any) ([]byte, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}
	return json.Marshal(metadata)
}
