package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const findAccountSQL = `
	SELECT id, type, owner_ref, currency, balance, allow_negative
	FROM ledger_accounts WHERE type = $1 AND owner_ref = $2 AND currency = $3`

// FindAccount reads an account without creating it; a missing one is
// ErrAccountNotFound.
func FindAccount(ctx context.Context, q Querier, accountType, ownerRef, currency string) (models.Account, error) {
	var a models.Account
	err := q.QueryRow(ctx, findAccountSQL, accountType, ownerRef, currency).
		Scan(&a.ID, &a.Type, &a.OwnerRef, &a.Currency, &a.Balance, &a.AllowNegative)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Account{}, models.ErrAccountNotFound
	}
	return a, err
}
