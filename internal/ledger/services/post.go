package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// Same key + same entries returns the original result with Replayed=true.
// Same key + different entries returns ErrIdempotencyConflict.
// A failed post writes nothing and leaves the key free.
func (l *Ledger) Post(ctx context.Context, req models.PostRequest) (models.PostResult, error) {
	if err := posting.Validate(req.IdempotencyKey, req.Entries); err != nil {
		return models.PostResult{}, err
	}
	fingerprint := posting.RequestFingerprint(req.Kind, req.Entries)
	metadataJSON, err := metadataAsJSON(req.Metadata)
	if err != nil {
		return models.PostResult{}, err
	}

	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return models.PostResult{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	transactionID, claimed, err := repository.ClaimIdempotencyKey(ctx, tx, req.Kind, req.IdempotencyKey, fingerprint, metadataJSON)
	if err != nil {
		return models.PostResult{}, fmt.Errorf("claim idempotency key: %w", err)
	}
	if !claimed {
		return replayExisting(ctx, tx, req.IdempotencyKey, fingerprint)
	}

	locked, err := repository.LockAccounts(ctx, tx, posting.SortedAccountIDs(req.Entries))
	if err != nil {
		return models.PostResult{}, fmt.Errorf("lock accounts: %w", err)
	}
	netChange := posting.NetChangeByAccount(req.Entries)
	if err := checkAccountsCanApply(locked, netChange); err != nil {
		return models.PostResult{}, err
	}

	if err := repository.WriteEntries(ctx, tx, transactionID, req.Entries, netChange); err != nil {
		return models.PostResult{}, fmt.Errorf("write entries: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.PostResult{}, fmt.Errorf("commit: %w", err)
	}
	return models.PostResult{TransactionID: transactionID}, nil
}

func metadataAsJSON(metadata map[string]any) ([]byte, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}
	return json.Marshal(metadata)
}
