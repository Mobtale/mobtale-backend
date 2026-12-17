package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// postIn does the work of a post inside tx; the caller commits or rolls back.
func postIn(ctx context.Context, tx pgx.Tx, req models.PostRequest) (models.PostResult, error) {
	if err := posting.Validate(req.IdempotencyKey, req.Entries); err != nil {
		return models.PostResult{}, err
	}
	fingerprint := posting.RequestFingerprint(req.Kind, req.Entries)
	metadataJSON, err := metadataAsJSON(req.Metadata)
	if err != nil {
		return models.PostResult{}, err
	}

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
	return models.PostResult{TransactionID: transactionID}, nil
}
